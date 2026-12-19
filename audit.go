package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const auditAttribution = "DAWID WILCZYŃSKI"
const auditMaxBytes = 10 << 20

type AuditEvent struct {
	Timestamp   string         `json:"timestamp"`
	Attribution string         `json:"attribution"`
	Action      string         `json:"action"`
	Target      string         `json:"target,omitempty"`
	Result      string         `json:"result"`
	Details     map[string]any `json:"details,omitempty"`
}

var auditMu sync.Mutex

func appendAudit(dataDir string, event AuditEvent) error {
	if event.Action == "" || event.Result == "" {
		return fmt.Errorf("audit event requires action and result")
	}
	event.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	event.Attribution = auditAttribution
	record, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("encode audit event: %w", err)
	}
	path := filepath.Join(dataDir, "audit.jsonl")
	auditMu.Lock()
	defer auditMu.Unlock()

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return fmt.Errorf("create audit directory: %w", err)
	}
	info, err := os.Stat(path)
	if err == nil && info.Size()+int64(len(record)+1) > auditMaxBytes {
		previous := path + ".1"
		if err := os.Remove(previous); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("rotate old audit log: %w", err)
		}
		if err := os.Rename(path, previous); err != nil {
			return fmt.Errorf("rotate audit log: %w", err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("inspect audit log: %w", err)
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	if _, err := file.Write(append(record, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write audit log: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close audit log: %w", err)
	}
	return nil
}

func readAudit(dataDir string, limit int) ([]AuditEvent, error) {
	file, err := os.Open(filepath.Join(dataDir, "audit.jsonl"))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	if limit < 1 || limit > 1000 {
		limit = 100
	}
	events := make([]AuditEvent, 0, limit)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		var event AuditEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("decode audit record: %w", err)
		}
		events = append(events, event)
		if len(events) > limit {
			copy(events, events[1:])
			events = events[:limit]
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read audit log: %w", err)
	}
	return events, nil
}

func formatAuditTimestamp(timestamp string) string {
	parsed, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return timestamp
	}
	return parsed.UTC().Format("2006-01-02 15:04 UTC")
}

func (s *Server) auditLog(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.authenticated(w, r, s.config.AdminToken) {
		return
	}
	events, err := readAudit(s.config.DataDir, 100)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, 200, map[string]any{"events": []AuditEvent{}, "count": 0})
			return
		}
		writeJSON(w, 500, map[string]string{"error": "cannot read audit log"})
		return
	}
	for i := range events {
		events[i].Timestamp = formatAuditTimestamp(events[i].Timestamp)
	}
	writeJSON(w, 200, map[string]any{"events": events, "count": len(events)})
}

func auditText(value string) string {
	return strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
}
