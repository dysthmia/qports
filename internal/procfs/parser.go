package procfs

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/dysthmia/qports.git/internal/ports"
)

type Parser struct {
}

type SocketSource struct {
	Protocol string
	Path     string
}

var sources = []SocketSource{
	{Protocol: "tcp", Path: "/proc/net/tcp"},
	{Protocol: "tcp6", Path: "/proc/net/tcp6"},
	{Protocol: "udp", Path: "/proc/net/udp"},
	{Protocol: "udp6", Path: "/proc/net/udp6"},
}

func (p *Parser) GetAllListeningSockets() (map[string][]ports.Socket, error) {
	res := make(map[string][]ports.Socket)

	var err error

	for _, source := range sources {
		res[source.Protocol], err = p.readFile(source)
		if err != nil {
			return nil, err
		}
	}

	return res, nil
}

func (p *Parser) readFile(source SocketSource) ([]ports.Socket, error) {
	file, err := os.Open(source.Path)
	if err != nil {
		return nil, fmt.Errorf("can't read file %q : %w", source.Path, err)
	}
	defer file.Close()

	sockets, err := parseSockets(file, source.Protocol)
	if err != nil {
		return nil, fmt.Errorf("can't parse sockets %w", err)
	}

	return sockets, nil
}

func parseSockets(r io.Reader, protocol string) ([]ports.Socket, error) {
	scanner := bufio.NewScanner(r)
	scanner.Scan() // Пропускаем заголовок

	scanLine := 1

	sockets := make([]ports.Socket, 0)
	for scanner.Scan() {
		line := scanner.Text()
		scanLine++

		socket, err := parseSocketLine(line)
		if err != nil {
			fmt.Println("can't parse socket at line %d: %w", scanLine, err)
			continue
		}

		socket.Protocol = protocol

		switch protocol {
		case "tcp", "tcp6":
			if socket.State != "LISTEN" {
				continue
			}
		case "udp", "udp6":
			if socket.State != "CLOSE" {
				continue
			}
			socket.State = "UNCONN"
		}

		sockets = append(sockets, socket)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan sockets: %w", err)
	}

	return sockets, nil
}
