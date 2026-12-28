package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const routeHeader = "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n"

func routeFile(t *testing.T, content string) string {
	file := filepath.Join(t.TempDir(), "route")
	require.NoError(t, os.WriteFile(file, []byte(routeHeader+content), 0644))
	return file
}

func cidr(t *testing.T, value string) net.Addr {
	ip, network, err := net.ParseCIDR(value)
	require.NoError(t, err)
	network.IP = ip
	return network
}

func addrsOf(t *testing.T, byInterface map[string][]string) func(string) ([]net.Addr, error) {
	return func(name string) ([]net.Addr, error) {
		values, ok := byInterface[name]
		if !ok {
			return nil, errors.New("no such interface: " + name)
		}
		addrs := []net.Addr{}
		for _, value := range values {
			addrs = append(addrs, cidr(t, value))
		}
		return addrs, nil
	}
}

func TestLanRoutesAreThePrivateNetworksOfTheDefaultRouteInterface(t *testing.T) {
	file := routeFile(t, ""+
		"eth0\t00000000\t0101A8C0\t0003\t0\t0\t0\t00000000\t0\t0\t0\n"+
		"eth0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n"+
		"docker0\t000011AC\t00000000\t0001\t0\t0\t0\t0000FFFF\t0\t0\t0\n")
	lan := NewLan(file, addrsOf(t, map[string][]string{
		"eth0":    {"192.168.1.209/24", "2a0d:3344:2d9:1b00:21e:6ff:fe49:169e/64", "fd00::5/64"},
		"docker0": {"172.17.0.1/16"},
	}))
	routes, err := lan.Routes()
	require.NoError(t, err)
	assert.Equal(t, []string{"192.168.1.0/24"}, routes)
}

func TestLanRoutesUseTheLowestMetricDefaultRoute(t *testing.T) {
	file := routeFile(t, ""+
		"wlan0\t00000000\t0100000A\t0003\t0\t0\t600\t00000000\t0\t0\t0\n"+
		"eth0\t00000000\t0101A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n")
	lan := NewLan(file, addrsOf(t, map[string][]string{
		"wlan0": {"10.0.0.7/8"},
		"eth0":  {"192.168.1.5/24", "192.168.7.5/24"},
	}))
	routes, err := lan.Routes()
	require.NoError(t, err)
	assert.Equal(t, []string{"192.168.1.0/24", "192.168.7.0/24"}, routes)
}

func TestLanRoutesSkipPublicAndCarrierGradeNatAddresses(t *testing.T) {
	file := routeFile(t, "eth0\t00000000\t01020304\t0003\t0\t0\t0\t00000000\t0\t0\t0\n")
	lan := NewLan(file, addrsOf(t, map[string][]string{
		"eth0": {"54.70.47.240/20", "100.72.1.2/10"},
	}))
	routes, err := lan.Routes()
	require.NoError(t, err)
	assert.Empty(t, routes)
}

func TestLanRoutesWithoutDefaultRouteAreEmpty(t *testing.T) {
	file := routeFile(t, "eth0\t0001A8C0\t00000000\t0001\t0\t0\t0\t00FFFFFF\t0\t0\t0\n")
	lan := NewLan(file, addrsOf(t, map[string][]string{}))
	routes, err := lan.Routes()
	require.NoError(t, err)
	assert.Empty(t, routes)
}
