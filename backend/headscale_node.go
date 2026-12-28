package main

import (
	"encoding/json"
	"fmt"
)

type HeadscaleNode struct {
	Id              uint64        `json:"id"`
	Name            string        `json:"name"`
	GivenName       string        `json:"given_name"`
	User            HeadscaleUser `json:"user"`
	IpAddresses     []string      `json:"ip_addresses"`
	Online          bool          `json:"online"`
	LastSeen        Timestamp     `json:"last_seen"`
	ApprovedRoutes  []string      `json:"approved_routes"`
	AvailableRoutes []string      `json:"available_routes"`
}

func (n HeadscaleNode) IsDevice(hostname string) bool {
	return n.User.Name == DeviceUser && n.Name == hostname
}

func HeadscaleNodes(executor Executor, headscale string) ([]HeadscaleNode, error) {
	output, err := executor.Run(headscale, "nodes", "list", "-o", "json")
	if err != nil {
		return nil, err
	}
	var nodes []HeadscaleNode
	if err := json.Unmarshal(output, &nodes); err != nil {
		return nil, fmt.Errorf("headscale nodes: %w: %s", err, output)
	}
	return nodes, nil
}
