package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/ports/model"
)

func WriteJSON(w io.Writer, entries []model.Entry, containers []docker.Container) error {
	if entries == nil {
		entries = []model.Entry{}
	}
	if containers == nil {
		containers = []docker.Container{}
	}

	result := struct {
		System           []model.Entry      `json:"system"`
		DockerContainers []docker.Container `json:"docker_containers"`
	}{
		System:           entries,
		DockerContainers: containers,
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "    ")

	if err := encoder.Encode(result); err != nil {
		return fmt.Errorf("can't encode output: %w", err)
	}

	return nil
}
