package main

import (
	"fmt"
	"os"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports/service"
)

func main() {
	entries, err := service.List()
	if err != nil {
		fmt.Println(err)
		return
	}

	cont, err := docker.GetDockerContainers()
	if err != nil {
		fmt.Println(err)
	}

	if err := output.WriteTable(os.Stdout, entries, cont); err != nil {
		fmt.Println(err)
		return
	}

}
