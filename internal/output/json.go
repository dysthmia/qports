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

	return writeJSON(w, result)
}

func WriteSystemJSON(w io.Writer, entries []model.Entry) error {
	if entries == nil {
		entries = []model.Entry{}
	}
	return writeJSON(w, struct {
		System []model.Entry `json:"system"`
	}{System: entries})
}

func WriteDockerJSON(w io.Writer, containers []docker.Container) error {
	if containers == nil {
		containers = []docker.Container{}
	}
	return writeJSON(w, struct {
		DockerContainers []docker.Container `json:"docker_containers"`
	}{DockerContainers: containers})
}

func writeJSON(w io.Writer, value any) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "    ")

	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("can't encode output: %w", err)
	}

	return nil
}
