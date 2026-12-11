package main

import (
	"fmt"
	"os"

	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports"
)

func main() {
	entries, err := ports.List()
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := output.WriteJSON(os.Stdout, entries); err != nil {
		fmt.Println(err)
		return
	}
}
