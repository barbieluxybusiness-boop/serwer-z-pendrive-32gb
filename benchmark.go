package main

import (
	"encoding/json"
	"net/http"
	"runtime"
	"time"
)

type BenchmarkReport struct {
	Iterations       int     `json:"iterations"`
	ElapsedMS        int64   `json:"elapsed_ms"`
	OperationsPerSec float64 `json:"operations_per_second"`
	AverageUS        float64 `json:"average_microseconds"`
	AllocatedBytes   uint64  `json:"allocated_bytes"`
	HeapBytes        uint64  `json:"heap_bytes"`
	CPUCount         int     `json:"cpu_count"`
}

func (s *Server) benchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if !s.requireAdminForRemoteAPI(w, r) {
		return
	}

	const iterations = 10000
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	for i := 0; i < iterations; i++ {
		_ = readMemory()
		_ = readDisk(s.config.DataDir)
	}
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	opsPerSecond := float64(iterations) / elapsed.Seconds()
	averageUS := float64(elapsed.Microseconds()) / iterations
	report := BenchmarkReport{
		Iterations:       iterations,
		ElapsedMS:        elapsed.Milliseconds(),
		OperationsPerSec: round(opsPerSecond),
		AverageUS:        round(averageUS),
		AllocatedBytes:   after.TotalAlloc - before.TotalAlloc,
		HeapBytes:        after.HeapAlloc,
		CPUCount:         runtime.NumCPU(),
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(report)
}
