package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const nodeExpiry = 35 * time.Second
const minHeartbeatInterval = 2 * time.Second
const maxRegisteredNodes = 2000
const maxMemoryUsedForPlacement = 85.0
const memoryTargetBytes = uint64(1_000_000_000_000)

type Heartbeat struct {
	ID     string       `json:"id"`
	CellID string       `json:"cell_id"`
	Status SystemStatus `json:"status"`
}

type Node struct {
	ID       string       `json:"id"`
	CellID   string       `json:"cell_id"`
	Status   SystemStatus `json:"status"`
	LastSeen time.Time    `json:"last_seen"`
}

type PlacementRequest struct {
	MemoryBytes uint64 `json:"memory_bytes"`
	CPUs        int    `json:"cpus"`
	CellID      string `json:"cell_id,omitempty"`
	DryRun      bool   `json:"dry_run"`
}

type Placement struct {
	NodeID string `json:"node_id"`
	CellID string `json:"cell_id"`
	Reason string `json:"reason"`
}

type CellSummary struct {
	ID              string `json:"id"`
	LiveNodes       int    `json:"live_nodes"`
	AvailableMemory uint64 `json:"available_memory_bytes"`
	FreeFlashBytes  uint64 `json:"free_flash_bytes"`
	CPUCapacity     int    `json:"cpu_capacity"`
}

type FabricCapacity struct {
	LiveNodes            int    `json:"live_nodes"`
	TotalMemoryBytes     uint64 `json:"total_memory_bytes"`
	AvailableMemoryBytes uint64 `json:"available_memory_bytes"`
	TotalFlashBytes      uint64 `json:"total_flash_bytes"`
	FreeFlashBytes       uint64 `json:"free_flash_bytes"`
	TargetBytes          uint64 `json:"target_bytes"`
	TargetAvailable      bool   `json:"target_available"`
	FlashTargetMet       bool   `json:"flash_target_met"`
	MemoryModel          string `json:"memory_model"`
}

func (s *Server) authenticated(w http.ResponseWriter, r *http.Request, expected string) bool {
	if expected == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "cluster token is not configured"})
		return false
	}
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return false
	}
	provided := strings.TrimPrefix(header, "Bearer ")
	if subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return false
	}
	return true
}

func (s *Server) requireAdminForRemoteAPI(w http.ResponseWriter, r *http.Request) bool {
	if s.config.Addr == "" || loopbackBind(s.config.Addr) {
		return true
	}
	return s.authenticated(w, r, s.config.AdminToken)
}

func (s *Server) agentHeartbeat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var heartbeat Heartbeat
	if err := decoder.Decode(&heartbeat); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid heartbeat"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "request must contain one JSON object"})
		return
	}
	if !validNodeID(heartbeat.ID) || !validNodeID(heartbeat.CellID) || heartbeat.Status.CPUCount < 1 ||
		heartbeat.Status.Hostname == "" || heartbeat.Status.OS == "" ||
		heartbeat.Status.Architecture == "" ||
		len(heartbeat.Status.Hostname) > 253 || len(heartbeat.Status.OS) > 32 ||
		len(heartbeat.Status.Architecture) > 32 ||
		heartbeat.Status.Memory.TotalBytes == 0 ||
		heartbeat.Status.Memory.Available > heartbeat.Status.Memory.TotalBytes ||
		heartbeat.Status.Memory.UsedPercent < 0 || heartbeat.Status.Memory.UsedPercent > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "heartbeat is missing valid node identity or system status"})
		return
	}
	expectedToken := s.config.AgentToken
	if len(s.config.AgentTokens) > 0 {
		expectedToken = s.config.AgentTokens[heartbeat.ID]
	}
	if !s.authenticated(w, r, expectedToken) {
		return
	}

	s.mu.Lock()
	if s.nodes == nil {
		s.nodes = make(map[string]Node)
	}
	now := time.Now().UTC()
	for id, node := range s.nodes {
		if now.Sub(node.LastSeen) > nodeExpiry {
			delete(s.nodes, id)
		}
	}
	if previous, ok := s.nodes[heartbeat.ID]; ok && time.Since(previous.LastSeen) < minHeartbeatInterval {
		s.mu.Unlock()
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "heartbeat rate limit exceeded"})
		return
	}
	if _, exists := s.nodes[heartbeat.ID]; !exists && len(s.nodes) >= maxRegisteredNodes {
		s.mu.Unlock()
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "node capacity reached"})
		return
	}
	_, alreadyRegistered := s.nodes[heartbeat.ID]
	if !alreadyRegistered {
		if err := appendAudit(s.config.DataDir, AuditEvent{
			Action:  "agent.registered",
			Target:  heartbeat.ID,
			Result:  "accepted",
			Details: map[string]any{"cell_id": heartbeat.CellID, "hostname": auditText(heartbeat.Status.Hostname)},
		}); err != nil {
			s.mu.Unlock()
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not record audit event"})
			return
		}
	}
	s.nodes[heartbeat.ID] = Node{ID: heartbeat.ID, CellID: heartbeat.CellID, Status: heartbeat.Status, LastSeen: now}
	s.mu.Unlock()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) listNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	now := time.Now()
	s.mu.RLock()
	nodes := make([]Node, 0, len(s.nodes))
	for _, node := range s.nodes {
		if now.Sub(node.LastSeen) <= nodeExpiry {
			nodes = append(nodes, node)
		}
	}
	s.mu.RUnlock()
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	writeJSON(w, http.StatusOK, map[string]any{"nodes": nodes, "count": len(nodes)})
}

func (s *Server) listCells(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	now := time.Now()
	s.mu.RLock()
	cellsByID := make(map[string]*CellSummary)
	for _, node := range s.nodes {
		if now.Sub(node.LastSeen) > nodeExpiry {
			continue
		}
		cell := cellsByID[node.CellID]
		if cell == nil {
			cell = &CellSummary{ID: node.CellID}
			cellsByID[node.CellID] = cell
		}
		cell.LiveNodes++
		cell.AvailableMemory += node.Status.Memory.Available
		cell.FreeFlashBytes += node.Status.Disk.FreeBytes
		cell.CPUCapacity += node.Status.CPUCount
	}
	s.mu.RUnlock()
	cells := make([]CellSummary, 0, len(cellsByID))
	for _, cell := range cellsByID {
		cells = append(cells, *cell)
	}
	sort.Slice(cells, func(i, j int) bool { return cells[i].ID < cells[j].ID })
	writeJSON(w, http.StatusOK, map[string]any{"cells": cells, "count": len(cells)})
}

func (s *Server) fabricCapacity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	now := time.Now()
	capacity := FabricCapacity{
		TargetBytes: memoryTargetBytes,
		MemoryModel: "aggregate remote host RAM; not local or USB-attached physical RAM",
	}
	s.mu.RLock()
	for _, node := range s.nodes {
		if now.Sub(node.LastSeen) > nodeExpiry {
			continue
		}
		capacity.LiveNodes++
		capacity.TotalMemoryBytes += node.Status.Memory.TotalBytes
		capacity.AvailableMemoryBytes += node.Status.Memory.Available
		capacity.TotalFlashBytes += node.Status.Disk.TotalBytes
		capacity.FreeFlashBytes += node.Status.Disk.FreeBytes
	}
	s.mu.RUnlock()
	capacity.TargetAvailable = capacity.AvailableMemoryBytes >= memoryTargetBytes
	capacity.FlashTargetMet = capacity.TotalFlashBytes >= memoryTargetBytes
	writeJSON(w, http.StatusOK, capacity)
}

func (s *Server) schedule(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	if !s.config.SchedulingEnabled {
		writeJSON(w, http.StatusLocked, map[string]string{"error": "scheduling is disabled; set SERVER_SCHEDULING_ENABLED=true to arm it"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request PlacementRequest
	if err := decoder.Decode(&request); err != nil || request.CPUs < 1 || request.CPUs > 4096 || request.MemoryBytes == 0 || !request.DryRun || (request.CellID != "" && !validNodeID(request.CellID)) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "provide positive cpus, memory_bytes, and dry_run=true; scheduling never starts workloads"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "request must contain one JSON object"})
		return
	}

	now := time.Now()
	s.mu.RLock()
	candidates := make([]Node, 0, len(s.nodes))
	for _, node := range s.nodes {
		if now.Sub(node.LastSeen) <= nodeExpiry &&
			(request.CellID == "" || node.CellID == request.CellID) &&
			node.Status.CPUCount >= request.CPUs &&
			node.Status.Memory.UsedPercent < maxMemoryUsedForPlacement &&
			node.Status.Memory.Available >= request.MemoryBytes {
			candidates = append(candidates, node)
		}
	}
	s.mu.RUnlock()
	if len(candidates) == 0 {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "no live node satisfies the requested resources"})
		return
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Status.Memory.UsedPercent == candidates[j].Status.Memory.UsedPercent {
			if candidates[i].CellID == candidates[j].CellID {
				return candidates[i].ID < candidates[j].ID
			}
			return candidates[i].CellID < candidates[j].CellID
		}
		return candidates[i].Status.Memory.UsedPercent > candidates[j].Status.Memory.UsedPercent
	})
	placement := Placement{NodeID: candidates[0].ID, CellID: candidates[0].CellID, Reason: "dry-run only: risk-aware bin-pack reuses the busiest eligible node while preserving memory headroom"}
	if err := appendAudit(s.config.DataDir, AuditEvent{
		Action:  "placement.previewed",
		Target:  placement.NodeID,
		Result:  "dry_run",
		Details: map[string]any{"cell_id": placement.CellID, "memory_bytes": request.MemoryBytes, "cpus": request.CPUs},
	}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not record audit event"})
		return
	}
	writeJSON(w, http.StatusOK, placement)
}

func validNodeID(id string) bool {
	if len(id) < 1 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') &&
			!(r >= '0' && r <= '9') && r != '-' && r != '_' && r != '.' {
			return false
		}
	}
	return true
}

func requireSecureCoordinator(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return &url.Error{Op: "parse", URL: raw, Err: err}
	}
	if parsed.Host == "" {
		return &url.Error{Op: "parse", URL: raw, Err: errInvalidCoordinatorScheme}
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return &url.Error{Op: "validate", URL: raw, Err: errInvalidCoordinatorScheme}
	}
	if parsed.Scheme == "https" {
		return nil
	}
	if parsed.Scheme != "http" {
		return &url.Error{Op: "validate", URL: raw, Err: errInvalidCoordinatorScheme}
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback()) {
		return nil
	}
	return errCoordinatorTLSRequired
}
