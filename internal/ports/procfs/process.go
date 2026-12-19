package procfs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/dysthmia/qports.git/internal/ports/model"
)

const (
	dir = "/proc/"
)

func listPIDs() ([]int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("can't read dir %q : %w", dir, err)
	}

	res := make([]int, 0)
	for _, entry := range entries {
		num, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		res = append(res, num)
	}

	return res, nil
}

func readProcess(pid int) (model.Process, error) {
	base := fmt.Sprintf("/proc/%d", pid)

	name, err := readProcessFile(base + "/comm")
	if err != nil {
		return model.Process{}, err
	}

	executable, err := os.Readlink(base + "/exe")
	if err != nil {
		return model.Process{}, fmt.Errorf("can't read executable: %w", err)
	}

	cmdline, err := readProcessFile(base + "/cmdline")
	if err != nil {
		return model.Process{}, err
	}

	stat, err := readProcessFile(base + "/stat")
	if err != nil {
		return model.Process{}, err
	}

	startTime, err := parseStartTime(stat)
	if err != nil {
		return model.Process{}, fmt.Errorf("can't parse start time: %w", err)
	}

	return model.Process{
		PID:        pid,
		Name:       strings.TrimSuffix(name, "\n"),
		Executable: executable,
		Command:    parseCommand(cmdline),
		StartTime:  startTime,
	}, nil
}

func readProcessInodes(pid int) ([]uint64, error) {
	path := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("can't read dir %q : %w", path, err)
	}

	inodes := make([]uint64, 0)

	for _, entry := range entries {
		target, err := os.Readlink(path + "/" + entry.Name())
		if err != nil {
			continue
		}

		var inode uint64
		if _, err := fmt.Sscanf(target, "socket:[%d]", &inode); err == nil {
			inodes = append(inodes, inode)
		}
	}

	return inodes, nil
}

func BuildProcessIndex() (map[uint64][]model.Process, error) {
	index := make(map[uint64][]model.Process)

	pids, err := listPIDs()
	if err != nil {
		return nil, fmt.Errorf("can't get list pids: %w", err)
	}

	for _, pid := range pids {
		inodes, err := readProcessInodes(pid)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
				continue
			}

			return nil, fmt.Errorf("can't read inodes of process: %w", err)
		}

		if len(inodes) == 0 {
			continue
		}

		process, err := readProcess(pid)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
				continue
			}

			return nil, fmt.Errorf("can't read process %d: %w", pid, err)
		}

		seen := make(map[uint64]struct{})

		for _, inode := range inodes {
			if _, exists := seen[inode]; exists {
				continue
			}

			index[inode] = append(index[inode], process)
			seen[inode] = struct{}{}
		}
	}

	return index, nil
}

func readProcessFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("can't open %q: %w", path, err)
	}
	defer file.Close()

	data, err := readFile(file)
	if err != nil {
		return "", fmt.Errorf("can't read %q: %w", path, err)
	}

	return data, nil
}

func readFile(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func parseCommand(data string) []string {
	if data == "" {
		return []string{}
	}

	data = strings.TrimSuffix(data, "\x00")

	return strings.Split(data, "\x00")
}

func parseStartTime(data string) (uint64, error) {
	end := strings.LastIndexByte(data, ')')

	if end == -1 {
		return 0, errors.New("invalid stat format")
	}

	fields := strings.Fields(data[end+1:])

	if len(fields) < 20 {
		return 0, errors.New("not enough stat fields")
	}

	startTime, err := strconv.ParseUint(fields[19], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid start time: %w", err)
	}

	return startTime, nil
}

func ProcessStartTime(pid int) (uint64, error) {
	stat, err := readProcessFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return 0, err
	}
	return parseStartTime(stat)
}
