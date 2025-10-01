package raft

// Package raft defines the interfaces for a Raft consensus module.
// TODO: Implement a real Raft protocol or integrate an existing library.

// LogEntry represents a single command to be replicated.
type LogEntry struct {
	Term    uint64
	Index   uint64
	Command []byte
}

// State represents the role of a node in the Raft cluster.
type State int

const (
	Follower State = iota
	Candidate
	Leader
)

// Storage abstracts the persistence for the Raft log and metadata.
type Storage interface {
	Append(entries ...LogEntry) error
	LastIndex() (uint64, error)
	Term(index uint64) (uint64, error)
}

// Transport abstracts node-to-node RPC communication.
type Transport interface {
	// TODO: Define AppendEntries/RequestVote RPC interfaces
}

// Node defines the operations of a Raft node.
type Node interface {
	Start() error
	Stop() error
	Apply(command []byte) (index uint64, err error)
	State() State
}
