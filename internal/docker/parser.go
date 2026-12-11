package docker

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func ListContainers(client *http.Client) ([]Container, error) {
	resp, err := client.Get("http://localhost/containers/json")
	if err != nil {
		return nil, fmt.Errorf("can't list containers: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("docker returned: %s", resp.Status)
	}

	containers := make([]Container, 0)
	decoder := json.NewDecoder(resp.Body)

	if err := decoder.Decode(&containers); err != nil {
		return nil, fmt.Errorf("can't decode containers : %w", err)
	}

	return containers, nil
}
