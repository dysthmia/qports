package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/ports/model"
)

func WriteTable(r io.Writer, entries []model.Entry, containers []docker.Container) error {
	if err := WriteSystemTable(r, entries); err != nil {
		return err
	}
	fmt.Fprintln(r, " ")
	if err := WriteDockerTable(r, containers); err != nil {
		return err
	}
	return nil
}

func WriteDockerTable(
	r io.Writer,
	containers []docker.Container,
) error {
	w := tabwriter.NewWriter(r, 0, 0, 3, ' ', 0)

	fmt.Fprintf(w, "Docker containers: (%d active)\n", len(containers))
	fmt.Fprintln(w, "Name\tAddress\tPrivate port\tPublic port\tType")

	for _, container := range containers {
		for _, name := range container.Names {
			for _, port := range container.Ports {
				fmt.Fprintf(
					w, "%s\t%s\t%d\t%d\t%s\n",
					name,
					port.IP,
					port.PrivatePort,
					port.PublicPort,
					port.Type,
				)
			}
		}
	}

	return w.Flush()
}

func WriteSystemTable(
	r io.Writer,
	entries []model.Entry,
) error {
	w := tabwriter.NewWriter(r, 0, 0, 3, ' ', 0)

	fmt.Fprintf(w, "System ports: (%d active)\n", len(entries))
	fmt.Fprintln(w, "Port\tProtocol\tPID\tProcess\tAddress")

	for _, entry := range entries {
		for _, process := range entry.Processes {
			fmt.Fprintf(
				w, "%d\t%s\t%d\t%s\t%s\n",
				entry.Socket.LocalAddr.Port(),
				entry.Socket.Protocol,
				process.PID,
				process.Name,
				entry.Socket.LocalAddr.Addr(),
			)
		}
	}

	return w.Flush()
}
