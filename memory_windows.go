//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

type memoryStatusEx struct {
	Length            uint32
	MemoryLoad        uint32
	TotalPhysical     uint64
	AvailablePhysical uint64
	TotalPageFile     uint64
	AvailablePageFile uint64
	TotalVirtual      uint64
	AvailableVirtual  uint64
	AvailableExtended uint64
}

func readMemory() Memory {
	status := memoryStatusEx{Length: uint32(unsafe.Sizeof(memoryStatusEx{}))}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	globalMemoryStatus := kernel32.NewProc("GlobalMemoryStatusEx")
	result, _, _ := globalMemoryStatus.Call(uintptr(unsafe.Pointer(&status)))
	if result == 0 {
		return Memory{}
	}
	used := uint64(0)
	if status.TotalPhysical >= status.AvailablePhysical {
		used = status.TotalPhysical - status.AvailablePhysical
	}
	return Memory{
		TotalBytes:  status.TotalPhysical,
		Available:   status.AvailablePhysical,
		UsedBytes:   used,
		UsedPercent: round(float64(status.MemoryLoad)),
	}
}

func readUptime() uint64 {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getTickCount64 := kernel32.NewProc("GetTickCount64")
	milliseconds, _, _ := getTickCount64.Call()
	return uint64(milliseconds / 1000)
}
