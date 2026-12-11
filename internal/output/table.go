package output

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/dysthmia/qports.git/internal/model"
)

func WriteTable(r io.Writer, entries []model.Entry) error {
	w := tabwriter.NewWriter(r, 0, 0, 3, ' ', 0)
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

	return w.Flush()
}
