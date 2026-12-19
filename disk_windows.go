//go:build windows

package main

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

func readDisk(path string) Disk {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return Disk{}
	}
	directory, err := syscall.UTF16PtrFromString(absolute)
	if err != nil {
		return Disk{}
	}
	var freeToCaller, total, free uint64
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getDiskFreeSpace := kernel32.NewProc("GetDiskFreeSpaceExW")
	result, _, _ := getDiskFreeSpace.Call(
		uintptr(unsafe.Pointer(directory)),
		uintptr(unsafe.Pointer(&freeToCaller)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&free)),
	)
	if result == 0 {
		return Disk{}
	}
	used := uint64(0)
	if total >= free {
		used = total - free
	}
	percent := float64(0)
	if total > 0 {
		percent = float64(used) / float64(total) * 100
	}
	return Disk{
		TotalBytes:  total,
		FreeBytes:   free,
		UsedBytes:   used,
		UsedPercent: round(percent),
		Filesystem:  "Windows drive",
	}
}
