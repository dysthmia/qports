package docker

import (
	"fmt"
	"net/http"
	"net/url"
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

// StopContainer останавливает контейнер Docker но не удаляет его
func StopContainer(id string, force bool) error {
	client := newDockerClient("/var/run/docker.sock")
	defer client.CloseIdleConnections()
	action := "stop"
	if force {
		action = "kill"
	}
	req, err := http.NewRequest(http.MethodPost, "http://localhost/containers/"+url.PathEscape(id)+"/"+action, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("docker %s %s: %w", action, id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotModified {
		return fmt.Errorf("docker %s %s: %s", action, id, resp.Status)
	}
	return nil
}
