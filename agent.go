package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
)

var (
	errInvalidCoordinatorScheme = errors.New("coordinator URL must use HTTPS or loopback HTTP")
	errCoordinatorTLSRequired   = errors.New("remote coordinator must use HTTPS")
)

func runAgent(config Config) error {
	runtime.GOMAXPROCS(1)
	debug.SetMemoryLimit(48 << 20)
	debug.SetGCPercent(50)

	if config.Coordinator == "" {
		return errors.New("SERVER_COORDINATOR is required in agent mode")
	}
	if len(config.AgentToken) < 32 {
		return errors.New("SERVER_AGENT_TOKEN must be at least 32 characters")
	}
	if err := requireSecureCoordinator(config.Coordinator); err != nil {
		return err
	}
	if config.NodeID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			return fmt.Errorf("read hostname: %w", err)
		}
		config.NodeID = strings.NewReplacer(" ", "-", "/", "-", "\\", "-").Replace(hostname)
	}
	if !validNodeID(config.NodeID) {
		return errors.New("SERVER_NODE_ID must contain only letters, numbers, '.', '_' or '-' and be 1-64 characters")
	}
	dataDir := config.DataDir
	if dataDir == "" {
		dataDir = "."
	}
	if _, err := os.Stat(dataDir); err != nil {
		dataDir = "."
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := &http.Client{Timeout: 5 * time.Second}
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	log.Printf("agent %s reporting to %s every 10 seconds", config.NodeID, config.Coordinator)
	for {
		if err := sendHeartbeat(ctx, client, config, dataDir); err != nil && ctx.Err() == nil {
			log.Printf("heartbeat failed: %v", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func sendHeartbeat(ctx context.Context, client *http.Client, config Config, dataDir string) error {
	payload, err := json.Marshal(Heartbeat{ID: config.NodeID, CellID: config.CellID, Status: readSystemStatus(dataDir)})
	if err != nil {
		return fmt.Errorf("encode heartbeat: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, config.Coordinator+"/api/agents/heartbeat", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create heartbeat request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+config.AgentToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("send heartbeat: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		return fmt.Errorf("coordinator returned HTTP %d", response.StatusCode)
	}
	return nil
}
