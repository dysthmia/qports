package model

import "net/netip"

type Entry struct {
	Socket    Socket    `json:"socket"`
	Processes []Process `json:"processes"`
}

type Socket struct {
	Protocol  string         `json:"protocol"`
	LocalAddr netip.AddrPort `json:"local_addr"`
	State     string         `json:"state"`
	Inode     uint64         `json:"inode"`
	UID       uint32         `json:"uid"`
}

type Process struct {
	PID        int      `json:"pid"`
	Name       string   `json:"name"`
	Executable string   `json:"executable"`
	Command    []string `json:"command"`
	StartTime  uint64   `json:"start_time"`
}
