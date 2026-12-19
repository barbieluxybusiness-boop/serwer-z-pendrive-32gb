package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Addr              string
	DataDir           string
	BackupDir         string
	AgentToken        string
	AgentTokens       map[string]string
	AdminToken        string
	Coordinator       string
	NodeID            string
	CellID            string
	TLSCert           string
	TLSKey            string
	SchedulingEnabled bool
}

type Server struct {
	config         Config
	mu             sync.RWMutex
	civilizationMu sync.Mutex
	started        time.Time
	nodes          map[string]Node
}

type SystemStatus struct {
	Hostname      string `json:"hostname"`
	OS            string `json:"os"`
	Architecture  string `json:"architecture"`
	UptimeSeconds uint64 `json:"uptime_seconds"`
	CPUCount      int    `json:"cpu_count"`
	Memory        Memory `json:"memory"`
	Disk          Disk   `json:"disk"`
	GoHeapBytes   uint64 `json:"go_heap_bytes"`
}

type Memory struct {
	TotalBytes  uint64  `json:"total_bytes"`
	Available   uint64  `json:"available_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type Disk struct {
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
	Filesystem  string  `json:"filesystem"`
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func loadConfig() (Config, error) {
	config := Config{
		Addr:              env("SERVER_ADDR", "127.0.0.1:8080"),
		DataDir:           env("SERVER_DATA_DIR", "./data"),
		BackupDir:         env("SERVER_BACKUP_DIR", "./backups"),
		AgentToken:        os.Getenv("SERVER_AGENT_TOKEN"),
		AdminToken:        os.Getenv("SERVER_ADMIN_TOKEN"),
		Coordinator:       strings.TrimRight(os.Getenv("SERVER_COORDINATOR"), "/"),
		NodeID:            os.Getenv("SERVER_NODE_ID"),
		CellID:            env("SERVER_CELL_ID", "default"),
		TLSCert:           os.Getenv("SERVER_TLS_CERT"),
		TLSKey:            os.Getenv("SERVER_TLS_KEY"),
		SchedulingEnabled: strings.EqualFold(os.Getenv("SERVER_SCHEDULING_ENABLED"), "true"),
	}
	if tokenFile := os.Getenv("SERVER_AGENT_TOKENS_FILE"); tokenFile != "" {
		raw, err := os.ReadFile(tokenFile)
		if err != nil {
			return Config{}, fmt.Errorf("read agent token file: %w", err)
		}
		if err := json.Unmarshal(raw, &config.AgentTokens); err != nil {
			return Config{}, fmt.Errorf("decode agent token file: %w", err)
		}
		if len(config.AgentTokens) == 0 {
			return Config{}, fmt.Errorf("agent token file must contain at least one node token")
		}
		for nodeID, token := range config.AgentTokens {
			if !validNodeID(nodeID) || len(token) < 32 {
				return Config{}, fmt.Errorf("agent token file has invalid node ID or token for %q", nodeID)
			}
		}
	}
	return config, nil
}

func main() {
	configPath := flag.String("config", "", "optional environment file")
	agentMode := flag.Bool("agent", false, "run as a cluster telemetry agent")
	flag.Parse()
	if *configPath != "" {
		loadEnvironmentFile(*configPath)
	}

	config, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	if *agentMode {
		if !validNodeID(config.CellID) {
			log.Fatal("SERVER_CELL_ID must contain only letters, numbers, '.', '_' or '-' and be 1-64 characters")
		}
		if err := runAgent(config); err != nil {
			log.Fatalf("agent stopped: %v", err)
		}
		return
	}
	if !loopbackBind(config.Addr) && (config.TLSCert == "" || config.TLSKey == "") {
		log.Fatal("non-loopback binds require SERVER_TLS_CERT and SERVER_TLS_KEY; use HTTPS behind a trusted reverse proxy")
	}
	if (config.TLSCert == "") != (config.TLSKey == "") {
		log.Fatal("SERVER_TLS_CERT and SERVER_TLS_KEY must be configured together")
	}
	if !loopbackBind(config.Addr) {
		if len(config.AdminToken) < 32 {
			log.Fatal("non-loopback binds require a SERVER_ADMIN_TOKEN of at least 32 characters")
		}
		if len(config.AgentTokens) == 0 && len(config.AgentToken) < 32 {
			log.Fatal("non-loopback binds require per-node tokens in SERVER_AGENT_TOKENS_FILE")
		}
	}
	for _, dir := range []string{config.DataDir, config.BackupDir} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			log.Fatalf("create directory %s: %v", dir, err)
		}
	}

	server := &Server{config: config, started: time.Now(), nodes: make(map[string]Node)}
	if err := server.initializeCivilizations(); err != nil {
		log.Fatalf("initialize civilization tree: %v", err)
	}
	palCtx, stopPAL := context.WithCancel(context.Background())
	defer stopPAL()
	go server.startPALLoop(palCtx)
	go server.startCivilizationLoop(palCtx)
	handler := server.routes()
	httpServer := &http.Server{
		Addr:              config.Addr,
		Handler:           securityHeaders(handler),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	scheme := "http"
	if config.TLSCert != "" {
		scheme = "https"
	}
	log.Printf("server listening on %s://%s", scheme, config.Addr)
	var listenErr error
	if config.TLSCert != "" {
		listenErr = httpServer.ListenAndServeTLS(config.TLSCert, config.TLSKey)
	} else {
		listenErr = httpServer.ListenAndServe()
	}
	if listenErr != nil && listenErr != http.ErrServerClosed {
		log.Fatal(listenErr)
	}
}

func loopbackBind(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.dashboard)
	mux.HandleFunc("/health/live", s.healthLive)
	mux.HandleFunc("/health/ready", s.healthReady)
	mux.HandleFunc("/api/status", s.status)
	mux.HandleFunc("/api/backups", s.backups)
	mux.HandleFunc("/api/backups/create", s.createBackup)
	mux.HandleFunc("/api/metrics", s.status)
	mux.HandleFunc("/api/benchmark", s.benchmark)
	mux.HandleFunc("/api/agents/heartbeat", s.agentHeartbeat)
	mux.HandleFunc("/api/nodes", s.listNodes)
	mux.HandleFunc("/api/cells", s.listCells)
	mux.HandleFunc("/api/fabric/capacity", s.fabricCapacity)
	mux.HandleFunc("/api/audit", s.auditLog)
	mux.HandleFunc("/api/pal/latest", s.latestPAL)
	mux.HandleFunc("/api/dashboard", s.dashboardData)
	mux.HandleFunc("/api/schedule", s.schedule)
	mux.HandleFunc("/api/terminal", s.civilizationTerminal)
	return mux
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; img-src 'self' data:")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) healthLive(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "alive", "uptime_seconds": uint64(time.Since(s.started).Seconds())})
}

func (s *Server) healthReady(w http.ResponseWriter, _ *http.Request) {
	if err := os.MkdirAll(s.config.DataDir, 0o750); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "not_ready", "reason": "data directory unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready"})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}
	status := readSystemStatus(s.config.DataDir)
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) backups(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}
	entries, err := os.ReadDir(s.config.BackupDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot read backup directory"})
		return
	}
	type Backup struct {
		Name    string    `json:"name"`
		Size    int64     `json:"size"`
		Created time.Time `json:"created"`
	}
	backups := make([]Backup, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tar.gz") {
			continue
		}
		info, err := entry.Info()
		if err == nil {
			backups = append(backups, Backup{Name: entry.Name(), Size: info.Size(), Created: info.ModTime()})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"backups": backups})
}

func (s *Server) createBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}
	name, err := createBackup(s.config.DataDir, s.config.BackupDir)
	if err != nil {
		log.Printf("backup failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "backup failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": name})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readSystemStatus(dataDir string) SystemStatus {
	hostname, _ := os.Hostname()
	mem := readMemory()
	disk := readDisk(dataDir)
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	uptime := readUptime()
	return SystemStatus{
		Hostname:      hostname,
		OS:            runtime.GOOS,
		Architecture:  runtime.GOARCH,
		UptimeSeconds: uptime,
		CPUCount:      runtime.NumCPU(),
		Memory:        mem,
		Disk:          disk,
		GoHeapBytes:   m.HeapAlloc,
	}
}

func round(value float64) float64 {
	return float64(int(value*10+0.5)) / 10
}

func loadEnvironmentFile(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Printf("cannot read config %s: %v", path, err)
		return
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok {
			_ = os.Setenv(strings.TrimSpace(key), strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, dashboardHTML)
}

const dashboardHTML = `<!doctype html>
<html lang="pl">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="theme-color" content="#070a12"><title>ORTEKK OS SI</title>
<style>
:root{color-scheme:dark;--bg:#070a12;--panel:#101725;--line:#263248;--text:#f2f5fc;--muted:#99a8bd;--mint:#6cf0bf;--violet:#9a8cff;--amber:#ffc979}*{box-sizing:border-box}body{margin:0;font:15px/1.5 Inter,ui-sans-serif,system-ui,sans-serif;background:radial-gradient(ellipse at 12% -10%,#253362 0,transparent 38%),radial-gradient(ellipse at 94% 4%,#193c3b 0,transparent 25%),var(--bg);color:var(--text)}main{max-width:1180px;margin:auto;padding:32px 22px 56px}.top{display:flex;align-items:center;justify-content:space-between;gap:18px}.brand{display:flex;align-items:center;gap:13px}.sigil{width:42px;height:42px;border-radius:14px;background:linear-gradient(140deg,#82f3ce,#8c7dff);display:grid;place-items:center;color:#071012;font-weight:900;font-size:20px;box-shadow:0 0 32px #65e9c52b}h1{margin:0;font-size:clamp(26px,4vw,40px);letter-spacing:-.04em}.eyebrow{color:var(--mint);text-transform:uppercase;letter-spacing:.17em;font-size:11px;font-weight:800}.sub{color:var(--muted);margin:5px 0}.online{border:1px solid #285644;background:#10251e;color:var(--mint);border-radius:999px;padding:8px 13px;font-size:12px;font-weight:700}.pulse{display:inline-block;width:7px;height:7px;background:var(--mint);border-radius:50%;margin-right:7px;box-shadow:0 0 10px var(--mint)}.hero{margin:35px 0 18px;display:grid;grid-template-columns:1.35fr .65fr;gap:14px}.card{border:1px solid var(--line);background:linear-gradient(145deg,#141d2eeb,#0c121eeb);border-radius:20px;padding:22px;box-shadow:0 18px 55px #0002}.hero-card{min-height:205px;display:flex;flex-direction:column;justify-content:space-between;background:radial-gradient(ellipse at 84% 12%,#35336c77,transparent 38%),linear-gradient(145deg,#161f34,#0c121e)}h2{font-size:12px;text-transform:uppercase;letter-spacing:.15em;color:var(--muted);margin:0 0 13px}.hero-title{font-size:clamp(24px,4vw,38px);line-height:1.14;letter-spacing:-.04em;max-width:650px}.hero-title span{color:var(--mint)}.caption{color:var(--muted);max-width:620px;margin:12px 0 0}.score-card{display:flex;flex-direction:column;justify-content:center;align-items:flex-start}.score{font-size:clamp(60px,8vw,86px);font-weight:850;letter-spacing:-.08em;line-height:1;color:var(--mint)}.score small{font-size:20px;color:var(--muted);letter-spacing:0}.score-note{color:var(--muted);margin-top:12px;font-size:12px}.grid{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:14px}.metric{min-height:137px}.value{font-size:clamp(23px,3vw,31px);font-weight:780;letter-spacing:-.04em}.unit{font-size:12px;color:var(--muted);font-weight:500;letter-spacing:0}.detail{font-size:12px;color:var(--muted);margin-top:6px}.bar{height:6px;background:#232d3e;border-radius:99px;overflow:hidden;margin-top:16px}.fill{height:100%;width:0;background:linear-gradient(90deg,var(--mint),var(--violet));transition:width .5s ease}.wide{grid-column:span 2}.evidence{grid-column:span 2}.proof-list{display:grid;gap:10px}.proof-row{display:flex;justify-content:space-between;gap:14px;padding:9px 0;border-bottom:1px solid #222d3e}.proof-row:last-child{border:0}.proof-row span:first-child{color:var(--muted)}code{color:#c7c0ff;font-size:12px;overflow-wrap:anywhere}.actions{display:flex;align-items:center;gap:10px;margin-top:15px}button{border:1px solid #5550a0;background:#252147;color:white;border-radius:10px;padding:10px 13px;font-weight:700;cursor:pointer}button:hover{filter:brightness(1.17)}.stamp{color:var(--muted);font-size:11px;margin-left:auto}footer{margin-top:18px;color:#77859b;font-size:11px;display:flex;justify-content:space-between;gap:12px}.error{color:#ff9797}@media(max-width:850px){.grid{grid-template-columns:repeat(2,minmax(0,1fr))}.hero{grid-template-columns:1fr}.score-card{min-height:170px}.wide,.evidence{grid-column:span 2}}@media(max-width:520px){main{padding:22px 14px 40px}.grid{grid-template-columns:1fr}.wide,.evidence{grid-column:auto}.online{font-size:0}.pulse{margin:0}.card{padding:18px}.top{align-items:flex-start}}
</style><style>
.terminal{grid-column:span 4}.civilizations{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:7px;margin:12px 0}.civilization-row{padding:9px 11px;border:1px solid var(--line);border-radius:9px;color:var(--muted);font:12px ui-monospace,monospace;overflow-wrap:anywhere}.terminal-form label{display:block;color:var(--muted);font-size:12px;margin:12px 0 5px}.terminal-form input{flex:1;min-width:0;background:#0b111c;border:1px solid var(--line);border-radius:10px;padding:10px 12px;color:var(--text);font:inherit}.terminal-output{white-space:pre-wrap;overflow-wrap:anywhere;min-height:44px;color:var(--mint);font:12px/1.5 ui-monospace,monospace;margin:14px 0 0}@media(max-width:850px){.terminal{grid-column:span 2}}@media(max-width:520px){.terminal{grid-column:auto}.terminal-form .actions{align-items:stretch}}
</style></head>
<body><main>
<header class="top"><div class="brand"><div class="sigil">O</div><div><div class="eyebrow">ORTEKK · OS · SI</div><h1>ORTEKK OS SI</h1><p class="sub" id="host">Verifying live evidence…</p></div></div><span class="online"><i class="pulse"></i><span id="connection">VERIFYING</span></span></header>
<section class="hero"><article class="card hero-card"><div><div class="eyebrow">VERIFY × SHIP · CONTINUOUS LOOP</div><div class="hero-title">A system that leaves <span>verified residue.</span></div><p class="caption">Observe the live fabric, verify change across horizons, preserve every cycle as a linked evidence artifact.</p></div><div class="detail" id="cycle">Waiting for first verified cycle…</div></article><article class="card score-card"><h2>Evidence score</h2><div class="score"><span id="overall">—</span><small> / 100</small></div><div class="score-note">Integrity 40% · continuity 30% · capacity 30%</div><div class="bar" style="width:100%"><div class="fill" id="overallbar"></div></div></article></section>
<div class="grid">
<section class="card metric"><h2>Live nodes</h2><div class="value" id="nodes">—</div><p class="detail">Fresh verified heartbeats</p></section>
<section class="card metric"><h2>RAM pool · available</h2><div class="value" id="ram">—</div><div class="bar"><div class="fill" id="rambar"></div></div><p class="detail" id="ramdetail">Target: 1 TB aggregate</p></section>
<section class="card metric"><h2>Flash pool · total</h2><div class="value" id="flash">—</div><div class="bar"><div class="fill" id="flashbar"></div></div><p class="detail" id="flashdetail">Remote host storage</p></section>
<section class="card metric"><h2>Proof continuity</h2><div class="value"><span id="continuity">—</span><span class="unit"> / 100</span></div><div class="bar"><div class="fill" id="contbar"></div></div><p class="detail" id="cycles">96 verified cycles = full day</p></section>
<section class="card wide"><h2>Integrity chain</h2><div class="proof-list"><div class="proof-row"><span>Latest artifact</span><code id="artifact">Waiting for evidence</code></div><div class="proof-row"><span>Parent hash</span><code id="parent">—</code></div><div class="proof-row"><span>Evidence SHA-256</span><code id="hash">—</code></div><div class="proof-row"><span>Timestamp · cycle</span><code id="timestamp">—</code></div></div></section>
<section class="card evidence"><h2>Owner controls</h2><div class="value" style="font-size:20px">Signed releases only</div><p class="detail">Unverified updates are rejected. Private deployment topology and credentials stay outside the public repository.</p><div class="actions"><button id="refresh">Verify now</button><span class="stamp" id="updated">—</span></div></section>
<section class="card terminal"><h2>ORTEKK · Terminal SI</h2><p class="detail">Bounded local simulation. Branches grow autonomously; no shell, host commands, or network actions.</p><div id="civilizations" class="civilizations"></div><form id="terminal-form" class="terminal-form"><label for="terminal-input">Natural language or a branch's own ORTEKK token</label><div class="actions"><input id="terminal-input" maxlength="256" autocomplete="off" placeholder="pokaż drzewo · utwórz gałąź alfa · wstrzymaj civ-001"><button type="submit">Send</button></div></form><pre id="terminal-output" class="terminal-output" aria-live="polite">Ładowanie lokalnego drzewa…</pre></section>
</div></main>
<script>
const $=id=>document.getElementById(id), gib=n=>n?(n/1073741824).toFixed(2)+' GiB':'0 GiB',pct=n=>Math.max(0,Math.min(100,n||0)).toFixed(1)+'%';
let adminToken=sessionStorage.getItem('fabric_admin_token')||'';
async function load(){try{const headers=adminToken?{'Authorization':'Bearer '+adminToken}:{};let r=await fetch('/api/dashboard',{headers,cache:'no-store'});if(r.status===401){adminToken=prompt('Admin token for remote dashboard:')||'';if(adminToken)sessionStorage.setItem('fabric_admin_token',adminToken);r=await fetch('/api/dashboard',{headers:adminToken?{'Authorization':'Bearer '+adminToken}:{},cache:'no-store'})}if(!r.ok)throw Error('HTTP '+r.status);const d=await r.json(),c=d.capacity,p=d.latest_pal; $('connection').textContent='LIVE · VERIFIED';$('host').textContent=d.host.hostname+' · '+d.host.os+'/'+d.host.architecture;$('nodes').textContent=c.live_nodes;$('ram').textContent=gib(c.available_memory_bytes);$('rambar').style.width=pct(d.score.capacity_progress);$('ramdetail').textContent=pct(d.score.capacity_progress)+' of 1 TB aggregate target';$('flash').textContent=gib(c.total_flash_bytes);$('flashbar').style.width=pct(c.flash_target_met?100:(c.total_flash_bytes/1e12*100));$('flashdetail').textContent=gib(c.free_flash_bytes)+' currently free · remote flash';$('overall').textContent=d.score.overall.toFixed(1);$('overallbar').style.width=pct(d.score.overall);$('continuity').textContent=d.score.continuity.toFixed(1);$('contbar').style.width=pct(d.score.continuity);if(p){$('cycle').textContent='Cycle '+p.cycle+' · '+new Date(p.timestamp).toLocaleString('en-GB',{timeZone:'UTC'})+' UTC · '+p.decision;$('cycles').textContent=p.t_infinity.completed_cycles+' verified cycles · '+p.t_infinity.target_met_cycles+' at target';$('artifact').textContent=p.artifact_id;$('parent').textContent=p.parent_sha256||'GENESIS';$('hash').textContent=p.evidence_sha256;$('timestamp').textContent=new Date(p.timestamp).toLocaleString('en-GB',{timeZone:'UTC'})+' UTC · #'+p.cycle}else{$('cycle').textContent='No PAL cycle yet · waiting for verified evidence'}$('updated').textContent='Checked '+new Date(d.generated_at).toLocaleTimeString('en-GB',{timeZone:'UTC'})+' UTC'}catch(e){$('connection').textContent='UNVERIFIED';$('host').textContent='Evidence unavailable · '+e.message;$('host').classList.add('error')}}
$('refresh').onclick=load;
async function terminal(utterance){const headers={'Content-Type':'application/json',...(adminToken?{'Authorization':'Bearer '+adminToken}:{})};let r=await fetch('/api/terminal',{method:'POST',headers,body:JSON.stringify({utterance})});if(r.status===401){adminToken=prompt('Admin token for remote terminal:')||'';if(adminToken)sessionStorage.setItem('fabric_admin_token',adminToken);r=await fetch('/api/terminal',{method:'POST',headers:{...headers,'Authorization':'Bearer '+adminToken},body:JSON.stringify({utterance})})}const d=await r.json();if(!r.ok)throw Error(d.error||'HTTP '+r.status);$('terminal-output').textContent=d.message;const box=$('civilizations');box.replaceChildren();for(const c of d.civilizations||[]){const row=document.createElement('div');row.className='civilization-row';row.textContent=c.id+' · '+c.name+' · '+c.state+' · gen '+c.generation+' · '+c.language;box.append(row)}}
$('terminal-form').onsubmit=async e=>{e.preventDefault();const input=$('terminal-input');try{await terminal(input.value);input.value=''}catch(err){$('terminal-output').textContent='Odmowa: '+err.message}};
terminal('pokaż drzewo').catch(e=>{$('terminal-output').textContent='Terminal offline: '+e.message});
load();setInterval(load,15000);
</script></body></html>`
