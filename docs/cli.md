# CLI guide

qports inspects listening TCP sockets and unconnected UDP sockets on Linux. It reads system socket and process information from `/proc` and obtains container ports from Docker.

## Commands

### Show system and Docker ports

```bash
qports
qports --json
```

The default command displays system ports and Docker containers. It requires access to `/var/run/docker.sock`.

### Show system ports

```bash
qports system
qports sys --tcp --ipv4
qports system --pid 1234
qports system --process nginx
```

`sys` is an alias for `system`. The table shows rows for sockets with known processes; use `--json` to include socket records whose process information is unavailable.

### Show Docker ports

```bash
qports docker
qports d --udp --json
```

`d` is an alias for `docker`. Docker access is required.

### Inspect a port

```bash
qports info 8080
qports info 8080 --tcp --json
```

`info` accepts one port number from 1 to 65535. It shows matching system socket details, including protocol, address, state, inode, UID, and available process information. It does not show Docker container details. Listing filters and sorting apply to this command.

### Stop users of a port

```bash
qports kill 8080
qports kill 8080 --force
```

`kill` accepts one port number from 1 to 65535. It lists all identified processes associated with matching system sockets and running Docker containers publishing that port, then asks for confirmation (`y` or `yes`). By default it sends `SIGTERM` and asks Docker to stop matching containers. With `--force`, it uses `SIGKILL` and Docker's kill operation. Containers are stopped, not removed.

Filtering, sorting, and JSON flags are not supported by `kill`: it targets all identified users of the port. It reports errors and sockets whose owners cannot be identified. Sending a signal does not guarantee that a process has exited. If the Docker socket exists but cannot be accessed, the command returns an error.

### Help, version, and shell completion

```bash
qports --help
qports help info
qports kill --help
qports --version
qports completion --help
qports completion bash
qports completion zsh
qports completion fish
qports completion powershell
```

The completion commands print a shell-specific script. Run `qports completion <shell> --help` for installation instructions.

## Filters and output

These flags work with the default command, `system`, `docker`, and `info`:

| Flag | Description |
| --- | --- |
| `--tcp` | Show TCP sockets or ports. |
| `--udp` | Show UDP sockets or ports. |
| `--ipv4`, `--i4` | Show IPv4 addresses. |
| `--ipv6`, `--i6` | Show IPv6 addresses. |
| `--pid PID` | Show system sockets associated with this positive PID. |
| `--process NAME` | Show system sockets associated with this exact process name. |
| `--sort VALUE` | Sort by `port`, `port-desc`, `address`, or `address-desc`. |
| `--json` | Output JSON. |

For example:

```bash
qports system --udp --ipv4
qports system --tcp --i6 --sort port
qports system --pid 1234 --process nginx
qports docker --sort address-desc
qports info 8080 --ipv4 --json
```

Within the protocol and IP version groups, selecting neither option or both options includes both choices. Protocol and IP version filters combine: `--tcp --ipv4` selects IPv4 TCP. When `--pid` and `--process` are combined, the same process must match both conditions. These process filters apply to system sockets; Docker results are empty when either filter is used.

Docker ports are sorted within each container. Port sorting uses the public port. IP filters exclude Docker ports without an IP address, and filtering omits containers without matching ports. Without filters, containers with no ports remain in the output.

System results depend on the current network namespace and access to `/proc`. Insufficient permissions can leave process information unavailable.
