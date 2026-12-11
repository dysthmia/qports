package procfs

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/dysthmia/qports.git/internal/ports/model"
)

func decodeIPv4(raw string) (netip.Addr, error) {
	if len(raw) != 8 {
		return netip.Addr{}, fmt.Errorf("invalid IPv4 address %q", raw)
	}
	value, err := strconv.ParseUint(raw, 16, 32)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("decode IPv4: %w", err)
	}
	var bytes [4]byte
	binary.NativeEndian.PutUint32(bytes[:], uint32(value))
	return netip.AddrFrom4(bytes), nil
}

func decodeIPv6(raw string) (netip.Addr, error) {
	if len(raw) != 32 {
		return netip.Addr{}, fmt.Errorf("invalid IPv6 address %q", raw)
	}
	var bytes [16]byte
	for i := 0; i < 4; i++ {
		value, err := strconv.ParseUint(raw[i*8:i*8+8], 16, 32)
		if err != nil {
			return netip.Addr{}, fmt.Errorf("decode IPv6: %w", err)
		}
		binary.NativeEndian.PutUint32(bytes[i*4:i*4+4], uint32(value))
	}
	return netip.AddrFrom16(bytes), nil
}

func decodePort(raw string) (uint16, error) {
	if len(raw) != 4 {
		return 0, fmt.Errorf("invalid port %q", raw)
	}
	value, err := strconv.ParseUint(raw, 16, 16)
	if err != nil {
		return 0, fmt.Errorf("decode port: %w", err)
	}
	return uint16(value), nil
}

func parseLocalAddress(raw string) (netip.AddrPort, error) {
	ip, port, ok := strings.Cut(raw, ":")
	if !ok {
		return netip.AddrPort{}, fmt.Errorf("invalid address %q", raw)
	}
	var addr netip.Addr
	var err error
	switch len(ip) {
	case 8:
		addr, err = decodeIPv4(ip)
	case 32:
		addr, err = decodeIPv6(ip)
	default:
		return netip.AddrPort{}, fmt.Errorf("invalid address %q", raw)
	}
	if err != nil {
		return netip.AddrPort{}, err
	}
	value, err := decodePort(port)
	if err != nil {
		return netip.AddrPort{}, err
	}
	return netip.AddrPortFrom(addr, value), nil
}

func parseSocketLine(line string) (model.Socket, error) {
	columns := strings.Fields(line)
	if len(columns) < 10 {
		return model.Socket{}, fmt.Errorf("invalid socket format")
	}
	addr, err := parseLocalAddress(columns[1])
	if err != nil {
		return model.Socket{}, fmt.Errorf("local address: %w", err)
	}
	uid, err := strconv.ParseUint(columns[7], 10, 32)
	if err != nil {
		return model.Socket{}, fmt.Errorf("parse uid: %w", err)
	}
	inode, err := strconv.ParseUint(columns[9], 10, 64)
	if err != nil {
		return model.Socket{}, fmt.Errorf("parse inode: %w", err)
	}
	states := map[string]string{
		"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV",
		"04": "FIN_WAIT1", "05": "FIN_WAIT2", "06": "TIME_WAIT",
		"07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK",
		"0A": "LISTEN", "0B": "CLOSING",
	}
	state, ok := states[columns[3]]
	if !ok {
		state = "UNKNOWN"
	}
	return model.Socket{
		LocalAddr: addr,
		State:     state,
		Inode:     inode,
		UID:       uint32(uid),
	}, nil
}
