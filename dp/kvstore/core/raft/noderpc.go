// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

// Package raft is an implementation of the RAFT consensus algorithm.
package raft

// NodeRPC is the remote interface for Node to Node communication in the RAFT cluster.
type NodeRPC interface {

	// AppendEntries is used by the Leader to replicate logs and it is used as heartbeat.
	// The Leader will call the AppendEntries method on all nodes in the cluster.
	// Arguments
	// - term         : leader's term
	// - leaderID     : leader's ID to redirect calls to leader
	// - prevLogIndex : index of log entry immediately preceding new ones
	// - prevLogTerm  : Term of the prevLogIndex entry
	// - entries      : log entries to store (empty for heartbeat)
	// - leaderCommit : leader's commit index
	// Results
	// - term         : current term (for leader to update itself)
	// - success      : true if follower contained entry matching prevLogIndex and prevLogTerm
	AppendEntries(term, leaderID, prevLogIndex, prevLogTerm int, entries []string,
		leaderCommit int) (int, bool)

	// RequestVote is called by candidates to gather votes.
	// It returns the current term to update the candidate
	// It returns true when the candidate received vote.
	// Arguments
	// - term         : candidate's term
	// - candidateID  : candidate requesting vote
	// - lastLogIndex : index of candidate's last log entry
	// - lastLogTerm  : term of candidate's last log entry
	// Results
	// - term         : the current term, for candidate to update itself
	// - voteGranted  : true means candidate received vote
	RequestVote(term, candidateID, lastLogIndex, lastLogTerm int) (int, bool)
}
