package raft

import (
	"encoding/json"
	"net/netip"
	"os"

	"github.com/giovanniSba/raft-kv-store.git/raft"
	"github.com/giovanniSba/raft-kv-store.git/store"
)

// fields stored in init JSON file
type NodeConfig struct {
	ID     string `json:"id"`
	IPAddr string `json:"ip_addr"`
	Port   int    `json:"port"`
}

// Node roles enum
type NodeRole string

const (
	RoleLeader    NodeRole = "LEADER"
	RoleFollower  NodeRole = "FOLLOWER"
	RoleCandidate NodeRole = "CANDIDATE"
)

// actual raft node
type RaftNode struct {
	ID        string
	IPAddr    netip.AddrPort
	Role      NodeRole
	RaftState *raft.State
	KVStore   *store.Store
}

// create a new node with an empty store
func NewNode(
	id string,
	ipAddr netip.AddrPort,
) *RaftNode {
	return &RaftNode{
		ID:        id,
		IPAddr:    ipAddr,
		RaftState: NewState(),
		KVStore:   store.NewStore(),
	}
}

func LoadNodesFromJSON(path string) ([]*RaftNode, error) {
	// load file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// load all nodes config
	var nodesConfig []NodeConfig
	if err := json.Unmarshal(data, &nodesConfig); err != nil {
		return nil, err
	}

	var nodes []*RaftNode
	// for each config create a new node
	for _, conf := range nodesConfig {
		// parse addr
		ipAddr, err := netip.ParseAddr(conf.IPAddr)
		if err != nil {
			return nodes, err
		}
		addrPort := netip.AddrPortFrom(ipAddr, uint16(conf.Port))

		// create node
		newNode := NewNode(
			conf.ID,
			addrPort,
		)

		// append to node list
		nodes = append(nodes, newNode)
	}

	return nodes, nil
}
