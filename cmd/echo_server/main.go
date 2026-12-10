package main

import (
	"fmt"
	"net"
	"os"
)

func main() {
	fmt.Println("PID:", os.Getpid())

	listener, err := net.Listen("tcp", "127.0.0.1:18080")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	for {
		buf := make([]byte, 1024)

		_, err := conn.Read(buf)
		if err != nil {
			fmt.Println("cant read from connection:", err)
			break
		}

		_, err = conn.Write(buf)
		if err != nil {
			fmt.Println("cant write to connection:", err)
			break
		}
	}
}
