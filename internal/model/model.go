package model

import "net/netip"

type Entry struct {
	Socket    Socket
	Processes []Process
}

type Socket struct {
	Protocol  string
	LocalAddr netip.AddrPort
	State     string
	Inode     uint64
	UID       uint32
}

type Process struct {
	PID        int
	Name       string
	Executable string
	Command    []string
	StartTime  uint64
}
