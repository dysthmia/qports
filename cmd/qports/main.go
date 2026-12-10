package main

import (
	"fmt"

	"github.com/dysthmia/qports.git/internal/procfs"
)

func main() {
	// process := ports.Process{
	// 	PID:        11568,
	// 	Name:       "main",
	// 	Executable: "file.txt",
	// }

	// parser := procfs.NewParser(process, "tcp", false)
	// parser.FindSockets()
	//
	var parser procfs.Parser
	sockets, err := parser.GetAllListeningSockets()
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(sockets)
}
