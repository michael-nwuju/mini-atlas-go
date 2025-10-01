package shard

// Package shard manages shard metadata and routing within a replica set.
// TODO: Implement shard map, consistent hashing, and replica set membership.

type ShardID string

type NodeInfo struct {
	ID      string
	Address string
}

type ShardInfo struct {
	ID        ShardID
	Primaries []NodeInfo
	Replicas  []NodeInfo
}
