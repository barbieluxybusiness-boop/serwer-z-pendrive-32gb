package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const palInterval = 15 * time.Minute
const palMaxBytes = 10 << 20

type PALArtifact struct {
	ArtifactID  string      `json:"artifact_id"`
	ParentSHA   string      `json:"parent_sha256,omitempty"`
	Cycle       uint64      `json:"cycle"`
	Timestamp   string      `json:"timestamp"`
	Attribution string      `json:"attribution"`
	T0          PALSnapshot `json:"t0_current"`
	T1          PALDelta    `json:"t1_since_previous"`
	TInfinity   PALHorizon  `json:"t_infinity"`
	Decision    string      `json:"decision"`
	EvidenceSHA string      `json:"evidence_sha256"`
}

type PALSnapshot struct {
	LiveNodes            int    `json:"live_nodes"`
	TotalMemoryBytes     uint64 `json:"total_memory_bytes"`
	AvailableMemoryBytes uint64 `json:"available_memory_bytes"`
	TotalFlashBytes      uint64 `json:"total_flash_bytes"`
	FreeFlashBytes       uint64 `json:"free_flash_bytes"`
	TargetBytes          uint64 `json:"target_bytes"`
	TargetMet            bool   `json:"target_met"`
	FlashTargetMet       bool   `json:"flash_target_met"`
}

type PALDelta struct {
	PreviousTimestamp string `json:"previous_timestamp,omitempty"`
	AvailableBytes    int64  `json:"available_bytes_delta"`
	FreeFlashBytes    int64  `json:"free_flash_bytes_delta"`
	LiveNodes         int    `json:"live_nodes_delta"`
	Verified          bool   `json:"verified"`
}

type PALHorizon struct {
	CompletedCycles uint64 `json:"completed_cycles"`
	TargetMetCycles uint64 `json:"target_met_cycles"`
	Residue         string `json:"residue"`
}

type DashboardScore struct {
	Overall          float64 `json:"overall"`
	Integrity        float64 `json:"integrity"`
	Continuity       float64 `json:"continuity"`
	CapacityProgress float64 `json:"capacity_progress"`
	Formula          string  `json:"formula"`
}

type DashboardSnapshot struct {
	GeneratedAt string           `json:"generated_at"`
	Host        SystemStatus     `json:"host"`
	Capacity    FabricCapacity  `json:"capacity"`
	LatestPAL   *PALArtifact     `json:"latest_pal,omitempty"`
	Score       DashboardScore   `json:"score"`
}

var palMu sync.Mutex

func (s *Server) currentPALSnapshot() PALSnapshot {
	now := time.Now()
	s.mu.RLock()
	defer s.mu.RUnlock()
	snapshot := PALSnapshot{TargetBytes: memoryTargetBytes}
	for _, node := range s.nodes {
		if now.Sub(node.LastSeen) > nodeExpiry {
			continue
		}
		snapshot.LiveNodes++
		snapshot.TotalMemoryBytes += node.Status.Memory.TotalBytes
		snapshot.AvailableMemoryBytes += node.Status.Memory.Available
		snapshot.TotalFlashBytes += node.Status.Disk.TotalBytes
		snapshot.FreeFlashBytes += node.Status.Disk.FreeBytes
	}
	snapshot.TargetMet = snapshot.AvailableMemoryBytes >= snapshot.TargetBytes
	snapshot.FlashTargetMet = snapshot.TotalFlashBytes >= snapshot.TargetBytes
	return snapshot
}

func (s *Server) runPALCycle() (PALArtifact, error) {
	palMu.Lock()
	defer palMu.Unlock()

	path := filepath.Join(s.config.DataDir, "pal-evidence.jsonl")
	previous, err := readLastPALArtifact(path)
	if os.IsNotExist(err) {
		previous, err = readLastPALArtifact(path + ".1")
	}
	if err != nil && !os.IsNotExist(err) {
		return PALArtifact{}, err
	}

	now := time.Now().UTC()
	snapshot := s.currentPALSnapshot()
	artifact := PALArtifact{
		Cycle:       1,
		Timestamp:   now.Format(time.RFC3339Nano),
		Attribution: auditAttribution,
		T0:          snapshot,
		T1:          PALDelta{Verified: true},
		Decision:    "observe_only_no_remote_mutation",
	}
	if err == nil {
		artifact.ParentSHA = previous.EvidenceSHA
		artifact.Cycle = previous.Cycle + 1
		artifact.T1.PreviousTimestamp = previous.Timestamp
		artifact.T1.AvailableBytes = signedDifference(snapshot.AvailableMemoryBytes, previous.T0.AvailableMemoryBytes)
		artifact.T1.FreeFlashBytes = signedDifference(snapshot.FreeFlashBytes, previous.T0.FreeFlashBytes)
		artifact.T1.LiveNodes = snapshot.LiveNodes - previous.T0.LiveNodes
	}
	artifact.TInfinity = PALHorizon{
		CompletedCycles: artifact.Cycle,
		Residue:         "pal-evidence.jsonl",
	}
	if snapshot.TargetMet {
		artifact.TInfinity.TargetMetCycles = 1
	}
	if err == nil {
		artifact.TInfinity.TargetMetCycles += previous.TInfinity.TargetMetCycles
	}
	digest, err := palDigest(artifact)
	if err != nil {
		return PALArtifact{}, fmt.Errorf("hash PAL evidence: %w", err)
	}
	artifact.EvidenceSHA = hex.EncodeToString(digest[:])
	artifact.ArtifactID = "pal-" + artifact.EvidenceSHA[:16]
	record, err := json.Marshal(artifact)
	if err != nil {
		return PALArtifact{}, fmt.Errorf("encode PAL evidence hash: %w", err)
	}
	if err := os.MkdirAll(s.config.DataDir, 0o750); err != nil {
		return PALArtifact{}, fmt.Errorf("create PAL evidence directory: %w", err)
	}
	if info, err := os.Stat(path); err == nil && info.Size()+int64(len(record)+1) > palMaxBytes {
		if err := os.Remove(path + ".1"); err != nil && !os.IsNotExist(err) {
			return PALArtifact{}, fmt.Errorf("rotate older PAL evidence: %w", err)
		}
		if err := os.Rename(path, path+".1"); err != nil {
			return PALArtifact{}, fmt.Errorf("rotate PAL evidence: %w", err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return PALArtifact{}, fmt.Errorf("inspect PAL evidence: %w", err)
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return PALArtifact{}, fmt.Errorf("open PAL evidence: %w", err)
	}
	if _, err := file.Write(append(record, '\n')); err != nil {
		_ = file.Close()
		return PALArtifact{}, fmt.Errorf("write PAL evidence: %w", err)
	}
	if err := file.Close(); err != nil {
		return PALArtifact{}, fmt.Errorf("close PAL evidence: %w", err)
	}
	return artifact, nil
}

func readLastPALArtifact(path string) (PALArtifact, error) {
	file, err := os.Open(path)
	if err != nil {
		return PALArtifact{}, err
	}
	defer file.Close()
	var last PALArtifact
	previousSHA := ""
	firstParentSHA := ""
	firstCycle := uint64(0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		var current PALArtifact
		if err := json.Unmarshal(scanner.Bytes(), &current); err != nil {
			return PALArtifact{}, fmt.Errorf("decode PAL evidence: %w", err)
		}
		if err := verifyPALArtifact(current); err != nil {
			return PALArtifact{}, err
		}
		if firstCycle == 0 {
			firstCycle = current.Cycle
			firstParentSHA = current.ParentSHA
		}
		if previousSHA != "" && current.ParentSHA != previousSHA {
			return PALArtifact{}, fmt.Errorf("PAL evidence parent hash mismatch at cycle %d", current.Cycle)
		}
		if previousSHA != "" && current.Cycle != last.Cycle+1 {
			return PALArtifact{}, fmt.Errorf("PAL evidence cycle gap at cycle %d", current.Cycle)
		}
		last = current
		previousSHA = current.EvidenceSHA
	}
	if err := scanner.Err(); err != nil {
		return PALArtifact{}, fmt.Errorf("read PAL evidence: %w", err)
	}
	if last.Cycle == 0 {
		return PALArtifact{}, fmt.Errorf("PAL evidence has no complete cycle")
	}
	if firstParentSHA != "" {
		parent, parentErr := readLastPALArtifact(path + ".1")
		if parentErr == nil && parent.EvidenceSHA != firstParentSHA {
			return PALArtifact{}, fmt.Errorf("PAL evidence archived parent hash mismatch at cycle %d", firstCycle)
		}
		if parentErr != nil && !os.IsNotExist(parentErr) {
			return PALArtifact{}, parentErr
		}
	}
	return last, nil
}

func palDigest(artifact PALArtifact) ([32]byte, error) {
	artifact.EvidenceSHA = ""
	artifact.ArtifactID = ""
	payload, err := json.Marshal(artifact)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(payload), nil
}

func verifyPALArtifact(artifact PALArtifact) error {
	digest, err := palDigest(artifact)
	if err != nil {
		return fmt.Errorf("encode PAL evidence for verification: %w", err)
	}
	expected := hex.EncodeToString(digest[:])
	if artifact.EvidenceSHA != expected {
		return fmt.Errorf("PAL evidence hash mismatch at cycle %d", artifact.Cycle)
	}
	if artifact.ArtifactID != "pal-"+expected[:16] {
		return fmt.Errorf("PAL evidence ID mismatch at cycle %d", artifact.Cycle)
	}
	return nil
}

func (s *Server) latestPAL(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	path := filepath.Join(s.config.DataDir, "pal-evidence.jsonl")
	artifact, err := readLastPALArtifact(path)
	if os.IsNotExist(err) {
		artifact, err = readLastPALArtifact(path + ".1")
	}
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, 200, map[string]any{"status": "no_cycles_yet"})
			return
		}
		writeJSON(w, 500, map[string]string{"error": "cannot read PAL evidence"})
		return
	}
	writeJSON(w, 200, artifact)
}

func (s *Server) dashboardData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}

	path := filepath.Join(s.config.DataDir, "pal-evidence.jsonl")
	artifact, err := readLastPALArtifact(path)
	if os.IsNotExist(err) {
		artifact, err = readLastPALArtifact(path + ".1")
	}
	if err != nil && !os.IsNotExist(err) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "PAL evidence failed verification"})
		return
	}

	capacity := s.currentPALSnapshot()
	score := scoreEvidence(capacity, artifact, err == nil)
	snapshot := DashboardSnapshot{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Host:        readSystemStatus(s.config.DataDir),
		Capacity: FabricCapacity{
			LiveNodes:            capacity.LiveNodes,
			TotalMemoryBytes:     capacity.TotalMemoryBytes,
			AvailableMemoryBytes: capacity.AvailableMemoryBytes,
			TotalFlashBytes:      capacity.TotalFlashBytes,
			FreeFlashBytes:       capacity.FreeFlashBytes,
			TargetBytes:          memoryTargetBytes,
			TargetAvailable:      capacity.TargetMet,
			FlashTargetMet:       capacity.FlashTargetMet,
			MemoryModel:          "aggregate remote host RAM; not local or USB-attached physical RAM",
		},
		Score: score,
	}
	if err == nil {
		snapshot.LatestPAL = &artifact
	}
	writeJSON(w, http.StatusOK, snapshot)
}

func scoreEvidence(capacity PALSnapshot, artifact PALArtifact, integrityVerified bool) DashboardScore {
	score := DashboardScore{
		Formula: "overall = 0.4*integrity + 0.3*continuity + 0.3*capacity_progress; prototype score, not a benchmark ranking",
	}
	if integrityVerified {
		score.Integrity = 100
		score.Continuity = minFloat(100, float64(artifact.TInfinity.CompletedCycles)/96*100)
	}
	if memoryTargetBytes > 0 {
		score.CapacityProgress = minFloat(100, float64(capacity.AvailableMemoryBytes)/float64(memoryTargetBytes)*100)
	}
	score.Overall = round(
		0.4*score.Integrity+
			0.3*score.Continuity+
			0.3*score.CapacityProgress,
	)
	return score
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func (s *Server) startPALLoop(ctx context.Context) {
	ticker := time.NewTicker(palInterval)
	defer ticker.Stop()
	for {
		if _, err := s.runPALCycle(); err != nil {
			log.Printf("PAL cycle failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func signedDifference(current, previous uint64) int64 {
	if current >= previous {
		delta := current - previous
		if delta > uint64(^uint64(0)>>1) {
			return int64(^uint64(0) >> 1)
		}
		return int64(delta)
	}
	delta := previous - current
	if delta > uint64(^uint64(0)>>1) {
		return -int64(^uint64(0) >> 1)
	}
	return -int64(delta)
}
