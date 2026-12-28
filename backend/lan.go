package main

import (
	"bufio"
	"net"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Lan struct {
	routeFile string
	addrs     func(name string) ([]net.Addr, error)
}

func NewLan(routeFile string, addrs func(name string) ([]net.Addr, error)) *Lan {
	return &Lan{routeFile: routeFile, addrs: addrs}
}

func (l *Lan) Routes() ([]string, error) {
	iface, err := l.defaultInterface()
	if err != nil || iface == "" {
		return nil, err
	}
	addrs, err := l.addrs(iface)
	if err != nil {
		return nil, err
	}
	routes := []string{}
	for _, addr := range addrs {
		network, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(network.IP)
		if !ok {
			continue
		}
		ip = ip.Unmap()
		if !ip.Is4() || !ip.IsPrivate() {
			continue
		}
		ones, _ := network.Mask.Size()
		route := netip.PrefixFrom(ip, ones).Masked().String()
		if !slices.Contains(routes, route) {
			routes = append(routes, route)
		}
	}
	slices.Sort(routes)
	return routes, nil
}

func (l *Lan) defaultInterface() (string, error) {
	file, err := os.Open(l.routeFile)
	if err != nil {
		return "", err
	}
	defer file.Close()
	iface := ""
	lowest := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 8 || fields[1] != "00000000" || fields[7] != "00000000" {
			continue
		}
		metric, err := strconv.Atoi(fields[6])
		if err != nil {
			continue
		}
		if iface == "" || metric < lowest {
			iface, lowest = fields[0], metric
		}
	}
	return iface, scanner.Err()
}

func InterfaceAddrs(name string) ([]net.Addr, error) {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return nil, err
	}
	return iface.Addrs()
}
