package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func testCivilizationServer(t *testing.T, addr string) *Server {
	t.Helper()
	server := &Server{
		config: Config{Addr: addr, AdminToken: "test-admin-token", DataDir: t.TempDir()},
	}
	if err := server.initializeCivilizations(); err != nil {
		t.Fatal(err)
	}
	return server
}

func sendTerminalRequest(t *testing.T, server *Server, utterance, token string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(terminalRequest{Utterance: utterance})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/terminal", bytes.NewReader(body))
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	return response
}

func TestCivilizationTreeAutonomouslyGrowsWithinLimits(t *testing.T) {
	server := testCivilizationServer(t, "127.0.0.1:8080")
	for i := 1; i < civilizationMaxCount; i++ {
		child, err := server.growCivilizationTree()
		if err != nil {
			t.Fatalf("growth cycle %d: %v", i, err)
		}
		if child.ID == "" || child.Language != ortekkVersion+"/"+child.ID {
			t.Fatalf("invalid autonomous child: %+v", child)
		}
		registry, err := server.loadCivilizationsLocked()
		if err != nil {
			t.Fatal(err)
		}
		parent, index := findCivilization(registry.Civilizations, child.ParentID)
		if index < 0 || countChildren(registry.Civilizations, parent.ID) > civilizationMaxChildren {
			t.Fatalf("child has invalid parent or sibling count: %+v", child)
		}
	}

	registry, err := server.loadCivilizationsLocked()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Civilizations) != civilizationMaxCount {
		t.Fatalf("civilization count = %d, want %d", len(registry.Civilizations), civilizationMaxCount)
	}
	if len(registry.Messages) != (civilizationMaxCount-1)*2 {
		t.Fatalf("ORTEKK message count = %d, want %d", len(registry.Messages), (civilizationMaxCount-1)*2)
	}
	ortekkBytes, jsonBytes := measureCivilizationMessages(registry.Messages)
	if ortekkBytes == 0 || jsonBytes <= ortekkBytes {
		t.Fatalf("unexpected payload sizes: ORTEKK=%d JSON=%d", ortekkBytes, jsonBytes)
	}
	if _, err := server.growCivilizationTree(); err != nil {
		t.Fatal(err)
	}
	root, _ := findCivilization(registry.Civilizations, "civ-root")
	for _, civ := range registry.Civilizations {
		if civ.ID != root.ID && civ.Lexicon["status"] == root.Lexicon["status"] {
			t.Fatalf("branches share language token %q", civ.Lexicon["status"])
		}
	}
}

func TestCivilizationTerminalUsesNaturalLanguageAndORTEKK(t *testing.T) {
	server := testCivilizationServer(t, "127.0.0.1:8080")
	started := sendTerminalRequest(t, server, "ORTEKK", "")
	if started.Code != http.StatusOK || !bytes.Contains(started.Body.Bytes(), []byte("ORTEKK OS SI aktywne")) {
		t.Fatalf("bare ORTEKK trigger status = %d, body=%s", started.Code, started.Body.String())
	}

	created := sendTerminalRequest(t, server, "utwórz gałąź alpha", "")
	if created.Code != http.StatusOK {
		t.Fatalf("create status = %d, body=%s", created.Code, created.Body.String())
	}
	registry, err := server.loadCivilizationsLocked()
	if err != nil {
		t.Fatal(err)
	}
	alpha, index := findCivilization(registry.Civilizations, "alpha")
	if index < 0 {
		t.Fatal("explicit branch was not created")
	}

	paused := sendTerminalRequest(t, server, alpha.Lexicon["pause"], "")
	if paused.Code != http.StatusOK {
		t.Fatalf("ORTEKK pause status = %d, body=%s", paused.Code, paused.Body.String())
	}
	registry, err = server.loadCivilizationsLocked()
	if err != nil {
		t.Fatal(err)
	}
	alpha, _ = findCivilization(registry.Civilizations, "alpha")
	if alpha.State != "paused" {
		t.Fatalf("ORTEKK command did not pause its own branch: %+v", alpha)
	}

	resumed := sendTerminalRequest(t, server, "wznów alpha", "")
	if resumed.Code != http.StatusOK {
		t.Fatalf("natural-language resume status = %d, body=%s", resumed.Code, resumed.Body.String())
	}
	registry, err = server.loadCivilizationsLocked()
	if err != nil {
		t.Fatal(err)
	}
	alpha, _ = findCivilization(registry.Civilizations, "alpha")
	if alpha.State != "active" {
		t.Fatalf("natural-language command did not resume branch: %+v", alpha)
	}

	flow := sendTerminalRequest(t, server, "pokaż przepływ", "")
	if flow.Code != http.StatusOK || !bytes.Contains(flow.Body.Bytes(), []byte("nie przepustowość sieci")) {
		t.Fatalf("flow response did not qualify payload measurement: status=%d body=%s", flow.Code, flow.Body.String())
	}
}

func TestCivilizationTerminalRejectsShellAndRequiresRemoteAuth(t *testing.T) {
	server := testCivilizationServer(t, "0.0.0.0:8080")
	unauthorized := sendTerminalRequest(t, server, "status", "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}
	shell := sendTerminalRequest(t, server, "exec rm -rf /", "test-admin-token")
	if shell.Code != http.StatusBadRequest {
		t.Fatalf("shell-like request status = %d, want %d", shell.Code, http.StatusBadRequest)
	}
}

func TestORTEKKWindowsTriggerIsExplicitAndBounded(t *testing.T) {
	launcher, err := os.ReadFile("scripts/windows/ORTEKK.bat")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(launcher)) != `@echo off
call "%~dp0Start-ORTEKK-OS-SI.bat"` {
		t.Fatalf("unexpected ORTEKK launcher contents: %q", launcher)
	}
	preparer, err := os.ReadFile("scripts/windows/Prepare-D.ps1")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(preparer), "Copy-Item -Force (Join-Path $PSScriptRoot 'ORTEKK.bat')") {
		t.Fatal("USB preparation does not install the explicit ORTEKK command")
	}
	if strings.Contains(strings.ToLower(string(preparer)), "autorun.inf") {
		t.Fatal("USB preparation must not configure autorun")
	}
}

func TestCivilizationInitializationPersistsRoot(t *testing.T) {
	server := testCivilizationServer(t, "127.0.0.1:8080")
	restarted := &Server{config: server.config}
	if err := restarted.initializeCivilizations(); err != nil {
		t.Fatal(err)
	}
	registry, err := restarted.loadCivilizationsLocked()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Civilizations) != 1 || registry.Civilizations[0].ID != "civ-root" {
		t.Fatalf("unexpected persisted root registry: %+v", registry)
	}
}
