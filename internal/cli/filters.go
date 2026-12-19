package cli

import (
	"fmt"
	"net/netip"
	"sort"

	"github.com/dysthmia/qports.git/internal/docker"
	"github.com/dysthmia/qports.git/internal/ports/model"
	"github.com/dysthmia/qports.git/internal/ports/service"
	"github.com/spf13/cobra"
)

func options(cmd *cobra.Command) (service.FilterOptions, service.SortingType, error) {
	flags := cmd.Flags()
	tcp, _ := flags.GetBool("tcp")
	udp, _ := flags.GetBool("udp")
	ipv4, _ := flags.GetBool("ipv4")
	ipv6, _ := flags.GetBool("ipv6")
	i4, _ := flags.GetBool("i4")
	i6, _ := flags.GetBool("i6")
	name, _ := flags.GetString("sort")
	pid, _ := flags.GetInt("pid")
	process, _ := flags.GetString("process")
	if flags.Changed("pid") && pid <= 0 {
		return service.FilterOptions{}, 0, fmt.Errorf("--pid must be a positive integer")
	}
	if flags.Changed("process") && process == "" {
		return service.FilterOptions{}, 0, fmt.Errorf("--process must not be empty")
	}
	sorts := map[string]service.SortingType{"": service.SortNone, "port": service.SortByPort, "port-desc": service.SortByPortDesc, "address": service.SortByAddress, "address-desc": service.SortByAddressDesc}
	order, ok := sorts[name]
	if !ok {
		return service.FilterOptions{}, 0, fmt.Errorf("invalid --sort value %q: use port, port-desc, address, or address-desc", name)
	}
	opts := service.FilterOptions{TCP: tcp, UDP: udp, IPv4: ipv4 || i4, IPv6: ipv6 || i6, ProcessName: process}
	if flags.Changed("pid") {
		opts.PID = &pid
	}
	return opts, order, nil
}

func filterEntries(cmd *cobra.Command, entries []model.Entry) ([]model.Entry, error) {
	opts, order, err := options(cmd)
	if err != nil {
		return nil, err
	}
	entries = service.Filter(entries, opts)
	return entries, service.Sort(entries, order)
}

// Docker ports are sorted within each container because the JSON output groups them by container.
func filterContainers(cmd *cobra.Command, containers []docker.Container) ([]docker.Container, error) {
	opts, order, err := options(cmd)
	if err != nil {
		return nil, err
	}
	if opts.PID != nil || opts.ProcessName != "" {
		return []docker.Container{}, nil
	}
	filtering := opts.TCP || opts.UDP || opts.IPv4 || opts.IPv6
	if !filtering && order == service.SortNone {
		return containers, nil
	}
	result := make([]docker.Container, 0, len(containers))
	for _, container := range containers {
		ports := make([]docker.Port, 0, len(container.Ports))
		for _, port := range container.Ports {
			if (opts.TCP || opts.UDP) && !(opts.TCP && port.Type == "tcp" || opts.UDP && port.Type == "udp") {
				continue
			}
			if opts.IPv4 || opts.IPv6 {
				addr, err := netip.ParseAddr(port.IP)
				if err != nil || !(opts.IPv4 && addr.Is4() || opts.IPv6 && addr.Is6()) {
					continue
				}
			}
			ports = append(ports, port)
		}
		if filtering && len(ports) == 0 {
			continue
		}
		sort.SliceStable(ports, func(i, j int) bool {
			switch order {
			case service.SortByPort:
				return ports[i].PublicPort < ports[j].PublicPort
			case service.SortByPortDesc:
				return ports[i].PublicPort > ports[j].PublicPort
			case service.SortByAddress, service.SortByAddressDesc:
				a, _ := netip.ParseAddr(ports[i].IP)
				b, _ := netip.ParseAddr(ports[j].IP)
				if order == service.SortByAddress {
					return a.Compare(b) < 0
				}
				return a.Compare(b) > 0
			}
			return false
		})
		container.Ports = ports
		result = append(result, container)
	}
	return result, nil
}
