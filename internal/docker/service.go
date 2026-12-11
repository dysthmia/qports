package docker

import (
	"fmt"
)

func GetDockerContainers() ([]Container, error) {
	client := newDockerClient("/var/run/docker.sock")
	defer client.CloseIdleConnections()

	containers, err := ListContainers(client)
	if err != nil {
		return nil, fmt.Errorf("can't get containers : %w", err)
	}

	return containers, nil
}
