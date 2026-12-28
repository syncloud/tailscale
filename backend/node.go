package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const DeviceUser = "device"

type Node struct {
	executor    Executor
	headscale   string
	tailscale   string
	loginServer string
	hostname    string
}

func NewNode(executor Executor, headscale, tailscale, loginServer, hostname string) *Node {
	return &Node{
		executor:    executor,
		headscale:   headscale,
		tailscale:   tailscale,
		loginServer: loginServer,
		hostname:    hostname,
	}
}

func (n *Node) Ensure(routes []string) error {
	running, err := n.running()
	if err != nil {
		return err
	}
	if running {
		return n.advertise(routes)
	}
	return n.join(routes)
}

func (n *Node) join(routes []string) error {
	userId, err := n.deviceUser()
	if err != nil {
		return err
	}
	output, err := n.executor.Run(n.headscale, "preauthkeys", "create", "--user", fmt.Sprint(userId), "--expiration", "10m", "-o", "json")
	if err != nil {
		return err
	}
	key := &PreAuthKey{}
	if err := json.Unmarshal(output, key); err != nil {
		return fmt.Errorf("preauth key: %w: %s", err, output)
	}
	_, err = n.executor.Run(n.tailscale, "up", "--reset",
		"--login-server="+n.loginServer,
		"--authkey="+key.Key,
		"--hostname="+n.hostname,
		"--accept-dns=false",
		"--netfilter-mode=off",
		"--advertise-routes="+strings.Join(routes, ","),
		"--timeout=60s",
	)
	return err
}

func (n *Node) advertise(routes []string) error {
	nodes, err := HeadscaleNodes(n.executor, n.headscale)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(nodes, func(node HeadscaleNode) bool { return node.IsDevice(n.hostname) })
	if index < 0 {
		return fmt.Errorf("no headscale node for %s", n.hostname)
	}
	node := nodes[index]
	if !sameRoutes(node.AvailableRoutes, routes) {
		_, err := n.executor.Run(n.tailscale, "set", "--advertise-routes="+strings.Join(routes, ","))
		if err != nil {
			return err
		}
	}
	if !sameRoutes(node.ApprovedRoutes, routes) {
		_, err := n.executor.Run(n.headscale, "nodes", "approve-routes", "--identifier", fmt.Sprint(node.Id), "--routes", strings.Join(routes, ","))
		return err
	}
	return nil
}

func (n *Node) Ips() ([]string, error) {
	output, err := n.executor.Run(n.tailscale, "ip")
	if err != nil {
		return nil, err
	}
	return strings.Fields(string(output)), nil
}

func (n *Node) running() (bool, error) {
	output, err := n.executor.Run(n.tailscale, "status", "--json")
	if err != nil {
		return false, nil
	}
	status := &Status{}
	if err := json.Unmarshal(output, status); err != nil {
		return false, fmt.Errorf("tailscale status: %w", err)
	}
	return status.BackendState == "Running", nil
}

func (n *Node) deviceUser() (uint64, error) {
	output, err := n.executor.Run(n.headscale, "users", "list", "-o", "json")
	if err != nil {
		return 0, err
	}
	var users []HeadscaleUser
	if err := json.Unmarshal(output, &users); err != nil {
		return 0, fmt.Errorf("headscale users: %w: %s", err, output)
	}
	for _, user := range users {
		if user.Name == DeviceUser {
			return user.Id, nil
		}
	}
	output, err = n.executor.Run(n.headscale, "users", "create", DeviceUser, "-o", "json")
	if err != nil {
		return 0, err
	}
	created := &HeadscaleUser{}
	if err := json.Unmarshal(output, created); err != nil {
		return 0, fmt.Errorf("headscale user create: %w: %s", err, output)
	}
	return created.Id, nil
}

func sameRoutes(left, right []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(left)), slices.Sorted(slices.Values(right)))
}
