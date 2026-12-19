# qports

A small Linux command-line tool for exploring network ports. See listening system sockets, their processes, and Docker container ports in one place; filter and sort the results; or inspect and stop the users of a specific port.

```bash
qports system --tcp --sort port
qports info 8080
```

Build from source with Go 1.27.4 or newer:

```bash
go build -o qports ./cmd/qports
./qports --help
```

The default view and Docker commands require access to the Docker socket. For all commands, flags, and examples, see the [CLI guide](docs/cli.md).

Licensed under the [MIT License](LICENSE).
