# qports

![Release](https://img.shields.io/github/v/release/dysthmia/qports)
![License](https://img.shields.io/github/license/dysthmia/qports)
![Platform](https://img.shields.io/badge/platform-Linux-blue)

A small Linux command-line tool for exploring network ports. See listening system sockets, their processes, and Docker container ports in one place; filter and sort the results; or inspect and stop the users of a specific port.

## Features

- Inspect listening TCP and UDP sockets.
- Identify processes using network ports.
- Explore Docker container ports.
- Filter and sort results.
- Inspect and manage specific ports.

## Installation

### Linux (AMD64)

```bash
curl -fLO https://github.com/dysthmia/qports/releases/latest/download/qports-linux-amd64
sudo install -m 755 qports-linux-amd64 /usr/local/bin/qports
```

### Linux (ARM64)

```bash
curl -fLO https://github.com/dysthmia/qports/releases/latest/download/qports-linux-arm64
sudo install -m 755 qports-linux-arm64 /usr/local/bin/qports
```

Alternatively, download a binary from the
[Releases](https://github.com/dysthmia/qports/releases) page.

## Quick Start

```bash
qports
qports system --tcp --sort port
qports info 8080
qports --help
```

The default view and Docker commands require access to the Docker socket. For all commands, flags, and examples, see the [CLI guide](docs/cli.md).

## Requirements

- Linux (AMD64 or ARM64).
- Docker socket access for Docker-related commands
  and the default combined view.
- Additional permissions may be required to inspect
  or manage processes owned by other users.

## Build from Source

```bash
git clone https://github.com/dysthmia/qports.git
cd qports
go build -o qports ./cmd/qports
sudo install -m 755 qports /usr/local/bin/qports
```

## Uninstall

```bash
sudo rm /usr/local/bin/qports
```

## License

Distributed under the [MIT License](LICENSE).
