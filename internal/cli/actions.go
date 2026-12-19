package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/output"
	"github.com/dysthmia/qports.git/internal/ports/model"
	"github.com/dysthmia/qports.git/internal/ports/procfs"
	"github.com/dysthmia/qports.git/internal/ports/service"
	"github.com/spf13/cobra"
)

func parsePort(args []string) (uint16, error) {
	if len(args) != 1 {
		return 0, fmt.Errorf("provide exactly one port (1–65535)")
	}
	n, err := strconv.ParseUint(args[0], 10, 16)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("invalid port %q: expected 1–65535", args[0])
	}
	return uint16(n), nil
}

func InfoCommand() *cobra.Command {
	return &cobra.Command{Use: "info PORT", Short: "Show details about a system port", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		port, err := parsePort(args)
		if err != nil {
			return err
		}
		entries, err := service.Find(port)
		if err != nil {
			return err
		}
		entries, err = filterEntries(cmd, entries)
		if err != nil {
			return err
		}
		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			return output.WriteSystemJSON(cmd.OutOrStdout(), entries)
		}
		for _, entry := range entries {
			fmt.Fprintf(cmd.OutOrStdout(), "%s %s state=%s inode=%d uid=%d\n", entry.Socket.Protocol, entry.Socket.LocalAddr, entry.Socket.State, entry.Socket.Inode, entry.Socket.UID)
			if len(entry.Processes) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "  process: unavailable")
			}
			for _, p := range entry.Processes {
				fmt.Fprintf(cmd.OutOrStdout(), "  PID=%d name=%s executable=%s command=%q\n", p.PID, p.Name, p.Executable, p.Command)
			}
		}
		if len(entries) == 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "No system sockets found on port %d\n", port)
		}
		return nil
	}}
}

func portContainers(port uint16, containers []docker.Container) []docker.Container {
	result := make([]docker.Container, 0)
	for _, container := range containers {
		for _, p := range container.Ports {
			if p.PublicPort == port {
				result = append(result, container)
				break
			}
		}
	}
	return result
}

func KillCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "kill PORT", Short: "Stop all processes and Docker containers using a port", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		port, err := parsePort(args)
		if err != nil {
			return err
		}
		for _, name := range []string{"tcp", "udp", "ipv4", "ipv6", "i4", "i6", "pid", "process", "sort", "json"} {
			if cmd.Flags().Changed(name) {
				return fmt.Errorf("kill acts on all users of the port; --%s is not supported", name)
			}
		}
		entries, err := service.Find(port)
		if err != nil {
			return err
		}
		var containers []docker.Container
		if _, err := os.Stat("/var/run/docker.sock"); err == nil {
			containers, err = docker.GetDockerContainers()
			if err != nil {
				return err
			}
			containers = portContainers(port, containers)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot check Docker socket: %w", err)
		}
		processes := make(map[int]model.Process)
		unknown := false
		for _, entry := range entries {
			if len(entry.Processes) == 0 {
				unknown = true
			}
			for _, p := range entry.Processes {
				processes[p.PID] = p
			}
		}
		if len(processes) == 0 && len(containers) == 0 {
			if unknown {
				return fmt.Errorf("port %d has sockets whose owners cannot be identified; try sufficient permissions", port)
			}
			return fmt.Errorf("no processes or Docker containers found on port %d", port)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Port %d: the following targets will be stopped:\n", port)
		for _, p := range processes {
			fmt.Fprintf(cmd.OutOrStdout(), "  PID %d (%s)\n", p.PID, p.Name)
		}
		for _, c := range containers {
			fmt.Fprintf(cmd.OutOrStdout(), "  Docker container %s %v\n", c.ID, c.Names)
		}
		fmt.Fprint(cmd.OutOrStdout(), "Proceed? [y/N]: ")
		answer, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
		if strings.ToLower(strings.TrimSpace(answer)) != "y" && strings.ToLower(strings.TrimSpace(answer)) != "yes" {
			return fmt.Errorf("cancelled")
		}
		force, _ := cmd.Flags().GetBool("force")
		var failures []error
		for _, c := range containers {
			if err := docker.StopContainer(c.ID, force); err != nil {
				failures = append(failures, err)
			}
		}
		signal := syscall.SIGTERM
		if force {
			signal = syscall.SIGKILL
		}
		for _, p := range processes {
			start, err := procfs.ProcessStartTime(p.PID)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("PID %d: %w", p.PID, err))
				continue
			}
			if start != p.StartTime {
				failures = append(failures, fmt.Errorf("PID %d was reused; skipped", p.PID))
				continue
			}
			if err := syscall.Kill(p.PID, signal); err != nil && !errors.Is(err, syscall.ESRCH) {
				failures = append(failures, fmt.Errorf("PID %d: %w", p.PID, err))
			}
		}
		if unknown {
			failures = append(failures, fmt.Errorf("some socket owners could not be identified; try sufficient permissions"))
		}
		if err := errors.Join(failures...); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Stop requests sent for port %d\n", port)
		return nil
	}}
	cmd.Flags().Bool("force", false, "Use SIGKILL instead of SIGTERM")
	return cmd
}
