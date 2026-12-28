package installer

import (
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resolvConf(t *testing.T, content string) string {
	file := path.Join(t.TempDir(), "resolv.conf")
	require.NoError(t, os.WriteFile(file, []byte(content), 0644))
	return file
}

func TestLanDnsFromDhcp(t *testing.T) {
	file := resolvConf(t, "domain home.arpa\nsearch home.arpa\nnameserver 192.168.1.1\n")
	dns, err := ReadLanDns(file, "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, LanDns{Domains: []string{"home.arpa"}, Nameservers: []string{"192.168.1.1"}}, dns)
}

func TestLanDnsKeepsOnlyPrivateIpv4Nameservers(t *testing.T) {
	file := resolvConf(t, "search lan Fritz.Box.\nnameserver 127.0.0.53\nnameserver 1.1.1.1\nnameserver fd00::1\nnameserver 10.0.0.1\nnameserver 10.0.0.1\n")
	dns, err := ReadLanDns(file, "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, LanDns{Domains: []string{"lan", "fritz.box"}, Nameservers: []string{"10.0.0.1"}}, dns)
}

func TestLanDnsSkipsTheDeviceDomainAndInvalidNames(t *testing.T) {
	file := resolvConf(t, "search device.syncloud.it bad_name home.arpa \"x\":\nnameserver 192.168.1.1\n")
	dns, err := ReadLanDns(file, "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, []string{"home.arpa"}, dns.Domains)
}

func TestLanDnsWithoutLanNameserverIsEmpty(t *testing.T) {
	file := resolvConf(t, "search home.arpa\nnameserver 127.0.0.11\n")
	dns, err := ReadLanDns(file, "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, LanDns{}, dns)
}

func TestLanDnsWithoutDomainIsEmpty(t *testing.T) {
	file := resolvConf(t, "nameserver 192.168.1.1\n")
	dns, err := ReadLanDns(file, "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, LanDns{}, dns)
}

func TestLanDnsWithoutResolvConfIsEmpty(t *testing.T) {
	dns, err := ReadLanDns(path.Join(t.TempDir(), "missing"), "device.syncloud.it")
	require.NoError(t, err)
	assert.Equal(t, LanDns{}, dns)
}
