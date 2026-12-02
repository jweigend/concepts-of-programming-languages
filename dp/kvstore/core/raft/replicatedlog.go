// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

// Package raft is an implementation of the RAFT consensus algorithm.
package raft

// ReplicatedLog is the transactional log for RAFT.
type ReplicatedLog struct {
}

// NewReplicatedLog constructs a ReplicatedLog.
func NewReplicatedLog() *ReplicatedLog {
	return new(ReplicatedLog)
}

// LastIndexAndTerm returns the index and term of the last log entry (0, 0 for an empty log).
// Log replication is not implemented, so the log is always empty.
func (l *ReplicatedLog) LastIndexAndTerm() (lastLogIndex, lastLogTerm int) {
	return 0, 0
}
