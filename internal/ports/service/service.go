package service

import (
	"fmt"
	"sort"

	"github.com/dysthmia/qports.git/internal/ports/model"
	"github.com/dysthmia/qports.git/internal/ports/procfs"
)

type ProcessProtocol string

const (
	ProcessProtocolTCP  ProcessProtocol = "tcp"
	ProcessProtocolTCP6 ProcessProtocol = "tcp6"
	ProcessProtocolUDP  ProcessProtocol = "udp"
	ProcessProtocolUDP6 ProcessProtocol = "udp6"
)

type FilterOptions struct {
	Protocol    ProcessProtocol
	TCP         bool
	UDP         bool
	IPv4        bool
	IPv6        bool
	Port        *uint16
	PID         *int
	ProcessName string
}

type SortingType int

const (
	SortNone SortingType = iota
	SortByPort
	SortByPortDesc
	SortByAddress
	SortByAddressDesc
)

func List() ([]model.Entry, error) {
	var parser procfs.Parser
	sockets, err := parser.GetAllListeningSockets()
	if err != nil {
		return nil, fmt.Errorf("can't get sockets : %w", err)
	}

	processIndex, err := procfs.BuildProcessIndex()
	if err != nil {
		return nil, fmt.Errorf("can't get process : %w", err)
	}

	entries := make([]model.Entry, 0, len(sockets))
	for _, socket := range sockets {
		entries = append(entries, model.Entry{
			Socket:    socket,
			Processes: processIndex[socket.Inode],
		})
	}

	return entries, nil
}

func Find(port uint16) ([]model.Entry, error) {
	entries, err := List()
	if err != nil {
		return nil, fmt.Errorf("can't get entries : %w", err)
	}

	res := make([]model.Entry, 0)

	for _, entry := range entries {
		entryPort := entry.Socket.LocalAddr.Port()
		if port != entryPort {
			continue
		}

		res = append(res, entry)
	}

	return res, nil
}

func Filter(
	entries []model.Entry,
	opts FilterOptions,
) []model.Entry {
	res := make([]model.Entry, 0, len(entries))
	for _, entry := range entries {
		protocol := ProcessProtocol(entry.Socket.Protocol)
		if (opts.TCP || opts.UDP) && !(opts.TCP && (protocol == ProcessProtocolTCP || protocol == ProcessProtocolTCP6) || opts.UDP && (protocol == ProcessProtocolUDP || protocol == ProcessProtocolUDP6)) {
			continue
		}
		if (opts.IPv4 || opts.IPv6) && !(opts.IPv4 && (protocol == ProcessProtocolTCP || protocol == ProcessProtocolUDP) || opts.IPv6 && (protocol == ProcessProtocolTCP6 || protocol == ProcessProtocolUDP6)) {
			continue
		}
		if opts.Protocol != "" && ProcessProtocol(entry.Socket.Protocol) != opts.Protocol {
			continue
		}
		if opts.Port != nil && entry.Socket.LocalAddr.Port() != *opts.Port {
			continue
		}
		if opts.PID != nil || opts.ProcessName != "" {
			matched := false
			for _, process := range entry.Processes {
				if (opts.PID == nil || process.PID == *opts.PID) &&
					(opts.ProcessName == "" || process.Name == opts.ProcessName) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}

		res = append(res, entry)
	}
	return res
}

func Sort(
	entries []model.Entry,
	typeOfSort SortingType,
) error {
	switch typeOfSort {
	case SortNone:
		return nil
	case SortByPort:
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].Socket.LocalAddr.Port() <
				entries[j].Socket.LocalAddr.Port()
		})
	case SortByPortDesc:
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].Socket.LocalAddr.Port() >
				entries[j].Socket.LocalAddr.Port()
		})
	case SortByAddress:
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].Socket.LocalAddr.Addr().Compare(
				entries[j].Socket.LocalAddr.Addr(),
			) < 0
		})
	case SortByAddressDesc:
		sort.SliceStable(entries, func(i, j int) bool {
			return entries[i].Socket.LocalAddr.Addr().Compare(
				entries[j].Socket.LocalAddr.Addr(),
			) > 0
		})
	default:
		return fmt.Errorf("unknown sorting type: %d", typeOfSort)
	}

	return nil
}
