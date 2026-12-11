package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/ports/model"
)

func WriteTable(r io.Writer, entries []model.Entry, containers []docker.Container) error {
	w := tabwriter.NewWriter(r, 0, 0, 3, ' ', 0)

	fmt.Fprint(w, "SYSTEM\n")
	fmt.Fprintln(w, "PORT\tPROTOCOL\tPID\tPROCESS\tADDRESS")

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

	fmt.Fprintln(w, " ")

	fmt.Fprint(w, "DOCKER\n")
	fmt.Fprintln(w, "NAME\tADDRESS\tPRIVATE PORT\tPUBLIC PORT\tTYPE")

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
