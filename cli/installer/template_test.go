package installer

import (
	"encoding/json"
	"os"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/syncloud/golib/config"
	"gopkg.in/yaml.v3"
)

func testVariables() Variables {
	return Variables{
		App:           App,
		AppDir:        "/snap/tailscale/current",
		CommonDir:     "/var/snap/tailscale/common",
		DataDir:       "/var/snap/tailscale/current",
		Domain:        "device.syncloud.it",
		AppDomain:     "tailscale.device.syncloud.it",
		Hostname:      "device",
		Url:           "https://tailscale.device.syncloud.it",
		AuthUrl:       "https://auth.device.syncloud.it",
		AuthSocket:    "/var/snap/platform/current/authelia.socket",
		StunHost:      "stun.syncloud.it",
		StunPort:      StunPort,
		HeadscalePort: HeadscalePort,
		MetricsPort:   MetricsPort,
		GrpcPort:      GrpcPort,
		DerpStunPort:  DerpStunPort,
	}
}

func renderHeadscaleDns(t *testing.T, variables Variables) map[string]any {
	out := t.TempDir()
	require.NoError(t, config.Generate("../../config", out, variables))
	headscale := map[string]any{}
	content, err := os.ReadFile(path.Join(out, "headscale.yaml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(content, &headscale))
	return headscale["dns"].(map[string]any)
}

func TestTemplatesRenderLanDns(t *testing.T) {
	variables := testVariables()
	variables.LanDns = LanDns{Domains: []string{"home.arpa", "lan"}, Nameservers: []string{"192.168.1.1", "192.168.1.2"}}
	dns := renderHeadscaleDns(t, variables)
	split := dns["nameservers"].(map[string]any)["split"].(map[string]any)
	assert.Equal(t, []any{"1.1.1.1", "9.9.9.9", "2606:4700:4700::1111", "2620:fe::fe"}, split["device.syncloud.it"])
	assert.Equal(t, []any{"192.168.1.1", "192.168.1.2"}, split["home.arpa"])
	assert.Equal(t, []any{"192.168.1.1", "192.168.1.2"}, split["lan"])
	assert.Equal(t, []any{"home.arpa", "lan"}, dns["search_domains"])
}

func TestTemplatesRender(t *testing.T) {
	out := t.TempDir()
	variables := testVariables()
	require.NoError(t, config.Generate("../../config", out, variables))

	headscale := map[string]any{}
	content, err := os.ReadFile(path.Join(out, "headscale.yaml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(content, &headscale))
	assert.Equal(t, "https://tailscale.device.syncloud.it", headscale["server_url"])
	split := headscale["dns"].(map[string]any)["nameservers"].(map[string]any)["split"].(map[string]any)
	assert.Equal(t, []any{"1.1.1.1", "9.9.9.9", "2606:4700:4700::1111", "2620:fe::fe"}, split["device.syncloud.it"])
	assert.Len(t, split, 1)
	assert.Equal(t, []any{}, headscale["dns"].(map[string]any)["search_domains"])

	derp := map[string]any{}
	content, err = os.ReadFile(path.Join(out, "derp.yaml"))
	require.NoError(t, err)
	require.NoError(t, yaml.Unmarshal(content, &derp))
	nodes := derp["regions"].(map[any]any)[900].(map[string]any)["nodes"].([]any)
	assert.Equal(t, "stun.syncloud.it", nodes[0].(map[string]any)["hostname"])
	assert.Equal(t, "tailscale.device.syncloud.it", nodes[1].(map[string]any)["hostname"])

	backend := map[string]any{}
	content, err = os.ReadFile(path.Join(out, "backend.json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(content, &backend))
	assert.Equal(t, "/snap/tailscale/current/web", backend["web_dir"])
	assert.Equal(t, "/var/snap/platform/current/authelia.socket", backend["auth_socket"])
	assert.Equal(t, "https://auth.device.syncloud.it", backend["auth_url"])
}
