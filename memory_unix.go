//go:build !windows

package main

import (
	"os"
	"strconv"
	"strings"
)

func readMemory() Memory {
	values := map[string]uint64{}
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Memory{}
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err == nil {
			values[key] = value * 1024
		}
	}
	total := values["MemTotal"]
	available := values["MemAvailable"]
	used := uint64(0)
	if total >= available {
		used = total - available
	}
	percent := float64(0)
	if total > 0 {
		percent = float64(used) / float64(total) * 100
	}
	return Memory{TotalBytes: total, Available: available, UsedBytes: used, UsedPercent: round(percent)}
}

func readUptime() uint64 {
	raw, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	value, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return uint64(value)
}
