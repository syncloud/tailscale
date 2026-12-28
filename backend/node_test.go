package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNodeRunningWithRoutesInPlaceDoesNothing(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"Running"}`
	executor.outputs["hs nodes list -o json"] = `[{"id":1,"name":"device","user":{"id":1,"name":"device"},"approved_routes":["192.168.1.0/24"],"available_routes":["192.168.1.0/24"]}]`
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure([]string{"192.168.1.0/24"}))
	assert.Equal(t, []string{"ts status --json", "hs nodes list -o json"}, executor.calls)
}

func TestNodeAdvertisesAndApprovesNewLanRoutes(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"Running"}`
	executor.outputs["hs nodes list -o json"] = `[{"id":2,"name":"phone","user":{"id":3,"name":"alice"}},{"id":7,"name":"device","user":{"id":1,"name":"device"}}]`
	executor.outputs["ts set"] = ""
	executor.outputs["hs nodes approve-routes"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure([]string{"192.168.1.0/24", "192.168.7.0/24"}))
	assert.Contains(t, executor.calls, "ts set --advertise-routes=192.168.1.0/24,192.168.7.0/24")
	assert.Contains(t, executor.calls, "hs nodes approve-routes --identifier 7 --routes 192.168.1.0/24,192.168.7.0/24")
}

func TestNodeApprovesRoutesAlreadyAdvertised(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"Running"}`
	executor.outputs["hs nodes list -o json"] = `[{"id":7,"name":"device","user":{"id":1,"name":"device"},"available_routes":["192.168.1.0/24"]}]`
	executor.outputs["hs nodes approve-routes"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure([]string{"192.168.1.0/24"}))
	assert.Equal(t, []string{"ts status --json", "hs nodes list -o json", "hs nodes approve-routes --identifier 7 --routes 192.168.1.0/24"}, executor.calls)
}

func TestNodeWithdrawsRoutesWhenLanIsGone(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"Running"}`
	executor.outputs["hs nodes list -o json"] = `[{"id":7,"name":"device","user":{"id":1,"name":"device"},"approved_routes":["192.168.1.0/24"],"available_routes":["192.168.1.0/24"]}]`
	executor.outputs["ts set"] = ""
	executor.outputs["hs nodes approve-routes"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure(nil))
	assert.Contains(t, executor.calls, "ts set --advertise-routes=")
	assert.Contains(t, executor.calls, "hs nodes approve-routes --identifier 7 --routes ")
}

func TestNodeRunningWithoutHeadscaleNodeFails(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"Running"}`
	executor.outputs["hs nodes list -o json"] = `[{"id":7,"name":"device","user":{"id":3,"name":"alice"}}]`
	assert.Error(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure(nil))
}

func TestNodeJoinsWithNewKeyForExistingUser(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"NeedsLogin"}`
	executor.outputs["hs users list -o json"] = `[{"id":3,"name":"alice"},{"id":7,"name":"device"}]`
	executor.outputs["hs preauthkeys create --user 7"] = `{"key":"hskey-auth-abc"}`
	executor.outputs["ts up"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure([]string{"192.168.1.0/24"}))
	assert.Contains(t, executor.calls, "ts up --reset --login-server=http://127.0.0.1:18731 --authkey=hskey-auth-abc --hostname=device --accept-dns=false --netfilter-mode=off --advertise-routes=192.168.1.0/24 --timeout=60s")
}

func TestNodeCreatesDeviceUser(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = `{"BackendState":"NeedsLogin"}`
	executor.outputs["hs users list -o json"] = `[]`
	executor.outputs["hs users create device -o json"] = `{"id":1,"name":"device"}`
	executor.outputs["hs preauthkeys create --user 1"] = `{"key":"k"}`
	executor.outputs["ts up"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure(nil))
	assert.Contains(t, executor.calls, "hs users create device -o json")
}

func TestNodeJoinsWhenTailscaledNotAnswering(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts status --json"] = ""
	executor.failing["ts status --json"] = true
	executor.outputs["hs users list -o json"] = `[{"id":1,"name":"device"}]`
	executor.outputs["hs preauthkeys create --user 1"] = `{"key":"k"}`
	executor.outputs["ts up"] = ""
	require.NoError(t, NewNode(executor, "hs", "ts", "http://127.0.0.1:18731", "device").Ensure(nil))
}

func TestNodeIps(t *testing.T) {
	executor := NewFakeExecutor()
	executor.outputs["ts ip"] = "100.64.0.1\nfd7a:115c:a1e0::1\n"
	ips, err := NewNode(executor, "hs", "ts", "", "").Ips()
	require.NoError(t, err)
	assert.Equal(t, []string{"100.64.0.1", "fd7a:115c:a1e0::1"}, ips)
}
