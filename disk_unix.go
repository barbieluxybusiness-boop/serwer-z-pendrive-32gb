//go:build !windows

package main

import (
	"path/filepath"
	"syscall"
)

func readDisk(path string) Disk {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return Disk{}
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(absolute, &stat); err != nil {
		return Disk{}
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	used := total - free
	percent := float64(0)
	if total > 0 {
		percent = float64(used) / float64(total) * 100
	}
	return Disk{TotalBytes: total, FreeBytes: free, UsedBytes: used, UsedPercent: round(percent)}
}
