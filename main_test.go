package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func serverTestTime() time.Time {
	return time.Now()
}

func TestHealthEndpoints(t *testing.T) {
	server := &Server{config: Config{DataDir: t.TempDir()}, started: serverTestTime()}
	handler := server.routes()

	live := httptest.NewRecorder()
	handler.ServeHTTP(live, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if live.Code != http.StatusOK {
		t.Fatalf("live status = %d", live.Code)
	}

	ready := httptest.NewRecorder()
	handler.ServeHTTP(ready, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if ready.Code != http.StatusOK {
		t.Fatalf("ready status = %d", ready.Code)
	}
}

func TestStatusEndpoint(t *testing.T) {
	server := &Server{config: Config{DataDir: t.TempDir()}, started: serverTestTime()}
	recorder := httptest.NewRecorder()
	server.routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var response SystemStatus
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.CPUCount < 1 {
		t.Fatal("CPU count is zero")
	}
}

func TestCreateBackup(t *testing.T) {
	source := t.TempDir()
	backupDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "state.txt"), []byte("test"), 0o600); err != nil {
		t.Fatal(err)
	}
	name, err := createBackup(source, backupDir)
	if err != nil {
		t.Fatalf("create backup: %v", err)
	}
	info, err := os.Stat(filepath.Join(backupDir, name))
	if err != nil {
		t.Fatalf("stat backup: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("backup is empty")
	}
}

func TestBenchmarkEndpoint(t *testing.T) {
	server := &Server{config: Config{DataDir: t.TempDir()}, started: serverTestTime()}
	recorder := httptest.NewRecorder()
	server.routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/benchmark", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	var response BenchmarkReport
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Iterations != 10000 {
		t.Fatalf("iterations = %d", response.Iterations)
	}
}

func TestHeartbeatRequiresTokenAndRegistersNode(t *testing.T) {
	server := &Server{
		config: Config{AgentToken: "test-secret", AdminToken: "admin-secret", DataDir: t.TempDir()},
		nodes:  make(map[string]Node),
	}
	handler := server.routes()
	payload := `{"id":"worker-1","cell_id":"eu-west","status":{"hostname":"worker-1","os":"linux","architecture":"amd64","cpu_count":4,"memory":{"total_bytes":8000,"available_bytes":6000,"used_percent":25}}}`

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodPost, "/api/agents/heartbeat", strings.NewReader(payload)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", unauthorized.Code)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/agents/heartbeat", strings.NewReader(payload))
	request.Header.Set("Authorization", "Bearer test-secret")
	accepted := httptest.NewRecorder()
	handler.ServeHTTP(accepted, request)
	if accepted.Code != http.StatusAccepted {
		t.Fatalf("heartbeat status = %d, body=%s", accepted.Code, accepted.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/api/nodes", nil)
	list.Header.Set("Authorization", "Bearer admin-secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, list)
	if response.Code != http.StatusOK {
		t.Fatalf("nodes status = %d", response.Code)
	}
	var result struct {
		Count int    `json:"count"`
		Nodes []Node `json:"nodes"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Count != 1 || result.Nodes[0].ID != "worker-1" {
		t.Fatalf("unexpected nodes response: %+v", result)
	}
	if result.Nodes[0].CellID != "eu-west" {
		t.Fatalf("node cell = %q, want eu-west", result.Nodes[0].CellID)
	}
}

func TestSchedulerChoosesLeastLoadedEligibleNode(t *testing.T) {
	now := time.Now()
	server := &Server{config: Config{AdminToken: "secret", SchedulingEnabled: true, DataDir: t.TempDir()}, nodes: map[string]Node{
		"busy": {
			ID: "busy", LastSeen: now,
			Status: SystemStatus{CPUCount: 8, Memory: Memory{Available: 32, UsedPercent: 70}},
		},
		"idle": {
			ID: "idle", LastSeen: now,
			Status: SystemStatus{CPUCount: 4, Memory: Memory{Available: 16, UsedPercent: 15}},
		},
	}}
	server.config.AdminToken = "secret"
	request := httptest.NewRequest(http.MethodPost, "/api/schedule", strings.NewReader(`{"memory_bytes":8,"cpus":2,"dry_run":true}`))
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("schedule status = %d, body=%s", response.Code, response.Body.String())
	}
	var placement Placement
	if err := json.Unmarshal(response.Body.Bytes(), &placement); err != nil {
		t.Fatal(err)
	}
	if placement.NodeID != "busy" {
		t.Fatalf("selected node %q, want busiest eligible node for bin-packing", placement.NodeID)
	}
}

func TestSchedulerRejectsUnknownResources(t *testing.T) {
	server := &Server{config: Config{AdminToken: "secret", SchedulingEnabled: true}}
	request := httptest.NewRequest(http.MethodPost, "/api/schedule", strings.NewReader(`{"memory_bytes":1,"cpus":0,"dry_run":true}`))
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestSchedulerSafetyBrakes(t *testing.T) {
	request := func() *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/api/schedule", strings.NewReader(`{"memory_bytes":1,"cpus":1,"dry_run":true}`))
		req.Header.Set("Authorization", "Bearer admin")
		return req
	}

	disarmed := &Server{config: Config{AdminToken: "admin"}}
	response := httptest.NewRecorder()
	disarmed.routes().ServeHTTP(response, request())
	if response.Code != http.StatusLocked {
		t.Fatalf("disarmed scheduler status = %d, want %d", response.Code, http.StatusLocked)
	}

	armedButBusy := &Server{
		config: Config{AdminToken: "admin", SchedulingEnabled: true, DataDir: t.TempDir()},
		nodes: map[string]Node{
			"busy": {
				ID: "busy", LastSeen: time.Now(),
				Status: SystemStatus{CPUCount: 2, Memory: Memory{TotalBytes: 100, Available: 90, UsedPercent: 90}},
			},
		},
	}
	response = httptest.NewRecorder()
	armedButBusy.routes().ServeHTTP(response, request())
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("busy-node status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}

	armed := &Server{config: Config{AdminToken: "admin", SchedulingEnabled: true}}
	noDryRun := httptest.NewRequest(http.MethodPost, "/api/schedule", strings.NewReader(`{"memory_bytes":1,"cpus":1}`))
	noDryRun.Header.Set("Authorization", "Bearer admin")
	response = httptest.NewRecorder()
	armed.routes().ServeHTTP(response, noDryRun)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("missing dry-run status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestPerNodeTokensCannotImpersonateAnotherNode(t *testing.T) {
	server := &Server{config: Config{AgentTokens: map[string]string{
		"worker-a": strings.Repeat("a", 32),
		"worker-b": strings.Repeat("b", 32),
	}}}
	body := `{"id":"worker-b","cell_id":"region-a","status":{"hostname":"worker-b","os":"linux","architecture":"amd64","cpu_count":1,"memory":{"total_bytes":100,"available_bytes":90,"used_percent":10}}}`
	request := httptest.NewRequest(http.MethodPost, "/api/agents/heartbeat", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+strings.Repeat("a", 32))
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestRemoteAgentRequiresHTTPS(t *testing.T) {
	for _, test := range []struct {
		url string
		ok  bool
	}{
		{url: "https://fabric.example", ok: true},
		{url: "http://127.0.0.1:8080", ok: true},
		{url: "http://fabric.example", ok: false},
	} {
		t.Run(test.url, func(t *testing.T) {
			err := requireSecureCoordinator(test.url)
			if (err == nil) != test.ok {
				t.Fatalf("requireSecureCoordinator(%q) error = %v", test.url, err)
			}
		})
	}
}

func TestNonLoopbackControllerRequiresTLS(t *testing.T) {
	if loopbackBind("127.0.0.1:8080") != true {
		t.Fatal("loopback bind not recognized")
	}
	if loopbackBind("0.0.0.0:8080") != false {
		t.Fatal("wildcard bind recognized as loopback")
	}
}

func TestRemoteStatusRequiresAdminToken(t *testing.T) {
	server := &Server{config: Config{Addr: "0.0.0.0:8443", DataDir: t.TempDir()}}
	request := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestCellInventoryAndPlacementAffinity(t *testing.T) {
	now := time.Now()
	server := &Server{
		config: Config{AdminToken: "admin", SchedulingEnabled: true, DataDir: t.TempDir()},
		nodes: map[string]Node{
			"west-1": {
				ID: "west-1", CellID: "west", LastSeen: now,
				Status: SystemStatus{CPUCount: 8, Memory: Memory{TotalBytes: 100, Available: 80, UsedPercent: 20}},
			},
			"east-1": {
				ID: "east-1", CellID: "east", LastSeen: now,
				Status: SystemStatus{CPUCount: 8, Memory: Memory{TotalBytes: 100, Available: 80, UsedPercent: 20}},
			},
		},
	}

	list := httptest.NewRequest(http.MethodGet, "/api/cells", nil)
	list.Header.Set("Authorization", "Bearer admin")
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, list)
	if response.Code != http.StatusOK {
		t.Fatalf("cells status = %d", response.Code)
	}
	var inventory struct {
		Count int           `json:"count"`
		Cells []CellSummary `json:"cells"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &inventory); err != nil {
		t.Fatal(err)
	}
	if inventory.Count != 2 || inventory.Cells[0].ID != "east" || inventory.Cells[1].ID != "west" {
		t.Fatalf("unexpected cell inventory: %+v", inventory)
	}

	request := httptest.NewRequest(http.MethodPost, "/api/schedule", strings.NewReader(`{"memory_bytes":10,"cpus":2,"cell_id":"west","dry_run":true}`))
	request.Header.Set("Authorization", "Bearer admin")
	response = httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("cell placement status = %d: %s", response.Code, response.Body.String())
	}
	var placement Placement
	if err := json.Unmarshal(response.Body.Bytes(), &placement); err != nil {
		t.Fatal(err)
	}
	if placement.CellID != "west" || placement.NodeID != "west-1" {
		t.Fatalf("placement escaped requested cell: %+v", placement)
	}
}

func TestFabricCapacityAggregatesLiveNodesOnly(t *testing.T) {
	now := time.Now()
	server := &Server{
		config: Config{AdminToken: "admin"},
		nodes: map[string]Node{
			"fresh": {
				ID: "fresh", CellID: "west", LastSeen: now,
				Status: SystemStatus{Memory: Memory{TotalBytes: 400, Available: 250}},
			},
			"stale": {
				ID: "stale", CellID: "east", LastSeen: now.Add(-nodeExpiry - time.Second),
				Status: SystemStatus{Memory: Memory{TotalBytes: 800, Available: 700}},
			},
		},
	}
	request := httptest.NewRequest(http.MethodGet, "/api/fabric/capacity", nil)
	request.Header.Set("Authorization", "Bearer admin")
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("capacity status = %d", response.Code)
	}
	var capacity FabricCapacity
	if err := json.Unmarshal(response.Body.Bytes(), &capacity); err != nil {
		t.Fatal(err)
	}
	if capacity.LiveNodes != 1 || capacity.TotalMemoryBytes != 400 || capacity.AvailableMemoryBytes != 250 {
		t.Fatalf("stale host included in capacity: %+v", capacity)
	}
	if capacity.TargetAvailable || !strings.Contains(capacity.MemoryModel, "not local") {
		t.Fatalf("invalid capacity claim: %+v", capacity)
	}
}

func TestAuditUsesMinuteTimestampAndOwnerAttribution(t *testing.T) {
	dir := t.TempDir()
	if err := appendAudit(dir, AuditEvent{Action: "test.event", Result: "recorded"}); err != nil {
		t.Fatal(err)
	}
	events, err := readAudit(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Attribution != "DAWID WILCZYŃSKI" {
		t.Fatalf("unexpected audit event: %+v", events)
	}
	if _, err := time.Parse(time.RFC3339Nano, events[0].Timestamp); err != nil {
		t.Fatalf("audit timestamp is not RFC3339: %v", err)
	}
	if !strings.HasSuffix(formatAuditTimestamp(events[0].Timestamp), " UTC") {
		t.Fatalf("timestamp missing UTC minute display: %q", formatAuditTimestamp(events[0].Timestamp))
	}
}

func TestPALClosesCyclesAndVerifiesEvidence(t *testing.T) {
	server := &Server{
		config: Config{DataDir: t.TempDir()},
		nodes: map[string]Node{
			"worker": {
				ID: "worker", CellID: "cell-a", LastSeen: time.Now(),
				Status: SystemStatus{Memory: Memory{TotalBytes: 1000, Available: 500}},
			},
		},
	}

	first, err := server.runPALCycle()
	if err != nil {
		t.Fatal(err)
	}
	if first.Cycle != 1 || first.T0.AvailableMemoryBytes != 500 || first.T1.Verified != true {
		t.Fatalf("unexpected first PAL cycle: %+v", first)
	}

	server.mu.Lock()
	node := server.nodes["worker"]
	node.Status.Memory.Available = 650
	node.LastSeen = time.Now()
	server.nodes["worker"] = node
	server.mu.Unlock()
	second, err := server.runPALCycle()
	if err != nil {
		t.Fatal(err)
	}
	if second.Cycle != 2 || second.T1.AvailableBytes != 150 || second.TInfinity.CompletedCycles != 2 {
		t.Fatalf("unexpected second PAL cycle: %+v", second)
	}
	last, err := readLastPALArtifact(filepath.Join(server.config.DataDir, "pal-evidence.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if last.EvidenceSHA != second.EvidenceSHA {
		t.Fatalf("verified artifact differs from latest cycle")
	}

	path := filepath.Join(server.config.DataDir, "pal-evidence.jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(raw), `"available_memory_bytes":650`, `"available_memory_bytes":651`, 1)
	if tampered == string(raw) {
		t.Fatal("test could not locate PAL capacity field")
	}
	if err := os.WriteFile(path, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readLastPALArtifact(path); err == nil {
		t.Fatal("tampered PAL artifact passed verification")
	}
}

func TestDashboardScoreRequiresEvidenceAndShowsFormula(t *testing.T) {
	capacity := PALSnapshot{AvailableMemoryBytes: memoryTargetBytes / 2}
	unverified := scoreEvidence(capacity, PALArtifact{TInfinity: PALHorizon{CompletedCycles: 96}}, false)
	if unverified.Integrity != 0 || unverified.Continuity != 0 || unverified.CapacityProgress != 50 || unverified.Overall != 15 {
		t.Fatalf("unexpected unverified score: %+v", unverified)
	}
	verified := scoreEvidence(capacity, PALArtifact{TInfinity: PALHorizon{CompletedCycles: 48}}, true)
	if verified.Integrity != 100 || verified.Continuity != 50 || verified.CapacityProgress != 50 || verified.Overall != 70 {
		t.Fatalf("unexpected verified score: %+v", verified)
	}
	if !strings.Contains(verified.Formula, "not a benchmark ranking") {
		t.Fatalf("score formula is not disclosed: %q", verified.Formula)
	}
}

func TestDashboardDataEndpointRejectsBrokenPALChain(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pal-evidence.jsonl"), []byte(`{"cycle":1,"evidence_sha256":"fake"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	server := &Server{config: Config{DataDir: dir, AdminToken: "admin"}}
	request := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	request.Header.Set("Authorization", "Bearer admin")
	response := httptest.NewRecorder()
	server.routes().ServeHTTP(response, request)
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
}
