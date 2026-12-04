package procfs

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/dysthmia/qports.git/internal/ports"
)

type parser struct {
	process  ports.Process
	protocol string
	ipv6     bool
}

func NewParser(
	process ports.Process,
	protocol string,
	ipv6 bool,
) *parser {
	return &parser{
		process:  process,
		protocol: protocol,
		ipv6:     ipv6,
	}
}

func (p *parser) FindSockets() ([]ports.Socket, error) {
	if p.protocol != "tcp" && p.protocol != "udp" {
		return nil, fmt.Errorf("unsupported 'protocol' %q", p.protocol)
	}

	inodes, err := p.getInodes()
	if err != nil {
		return nil, fmt.Errorf("can't get 'Inodes': %w", err)
	}

	name := p.protocol
	if p.ipv6 {
		name += "6"
	}
	file, err := os.Open("/proc/net/" + name)
	if err != nil {
		return nil, fmt.Errorf("open %s sockets: %w", name, err)
	}
	defer file.Close()

	return p.parseSockets(file, inodes)
}

func (p *parser) getInodes() ([]uint64, error) {
	path := fmt.Sprintf("/proc/%d/fd", p.process.PID)
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("read fd directory: %w", err)
	}

	inodes := make([]uint64, 0)
	for _, entry := range entries {
		target, err := os.Readlink(path + "/" + entry.Name())
		if err != nil {
			continue
		}
		var inode uint64
		if _, err := fmt.Sscanf(target, "socket:[%d]", &inode); err == nil {
			inodes = append(inodes, inode)
		}
	}
	return inodes, nil
}

func (p *parser) parseSockets(
	reader io.Reader,
	inodes []uint64,
) ([]ports.Socket, error) {
	set := make(map[string]struct{}, len(inodes))
	for _, inode := range inodes {
		set[strconv.FormatUint(inode, 10)] = struct{}{}
	}

	result := make([]ports.Socket, 0)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		columns := strings.Fields(line)
		if len(columns) < 10 {
			continue
		}
		if _, exists := set[columns[9]]; !exists {
			continue
		}
		socket, err := parseSocketLine(line)
		if err != nil {
			return nil, fmt.Errorf("parse socket: %w", err)
		}
		socket.Protocol = p.protocol
		if p.protocol == "udp" {
			socket.State = "UDP"
		}
		result = append(result, socket)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan sockets: %w", err)
	}
	return result, nil
}
