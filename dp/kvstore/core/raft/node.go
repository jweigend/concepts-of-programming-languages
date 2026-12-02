// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

// Package raft is a didactic implementation of RAFT: leader election only, log replication is not implemented.
package raft

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

// Node is a node in a Raft consensus cluster. It is called "server" in the original Raft paper.
// Node seems to be more accurate because we can run multiple nodes in a single server process.
type Node struct {
	id             int
	statemachine   *Statemachine
	replicatedLog  *ReplicatedLog
	electionTimer  timercontrol // runs only if the node is FOLLOWER or CANDIDATE
	heartbeatTimer timercontrol // runs only if the node is in LEADER state
	currentTerm    int
	votedFor       *int
	cluster        *Cluster // our cluster
	stopped        bool     // helper to simulate stopped nodes
	mutex          sync.Mutex
}

// NewNode constructor. Id starts with 0 for the first node and should be +1 for the next node.
func NewNode(id int) *Node {
	node := new(Node)
	node.id = id
	node.currentTerm = 0
	node.votedFor = nil
	node.statemachine = NewStatemachine()
	node.replicatedLog = NewReplicatedLog()

	node.electionTimer = createPeriodicTimer(
		func() time.Duration {
			return time.Duration(2000+rand.Intn(1000)) * time.Millisecond
		},
		func() { node.electionTimeout() })

	node.heartbeatTimer = createPeriodicTimer(
		func() time.Duration {
			return time.Duration(1000) * time.Millisecond
		},
		func() { node.heartbeatTimeout() })
	return node
}

// Start starts the node and the election timer. The cluster contains the remote interfaces of all other nodes.
func (n *Node) Start(cluster *Cluster) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	n.stopped = false
	n.cluster = cluster
	n.electionTimer.resetC <- true
}

// Stop stops all running timers and switches to follower state.
func (n *Node) Stop() {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	n.stopped = true
	n.heartbeatTimer.stopC <- true
	n.electionTimer.stopC <- true
	n.statemachine.Next(FOLLOWER)
}

// State returns the current state of the node. It is safe to call from other goroutines (e.g. the Cluster).
func (n *Node) State() State {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	return n.statemachine.Current()
}

// =====================================================================================================================
// Election
// =====================================================================================================================

// electionTimeout happens when a node receives no heartbeat in a given time period.
func (n *Node) electionTimeout() {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	// make shutdown safe
	if n.stopped {
		return
	}

	// the timer may have fired just before this node became LEADER
	if n.isLeader() {
		n.log("Election timeout ignored. Node is already LEADER.")
		return
	}

	n.log("Election timeout.")
	n.startElectionProcess()
}

// startElectionProcess sends a RequestVote request to other members in the cluster.
// If successful, we are the new leader in a new term.
// The caller must hold the mutex. It is released while other nodes are called.
func (n *Node) startElectionProcess() {
	n.currentTerm++ // new term starts now -> see 5.2
	n.statemachine.Next(CANDIDATE)
	n.votedFor = &n.id // vote for ourselves

	// Snapshot everything the election needs while holding the lock
	electionTerm := n.currentTerm
	lastLogIndex, lastLogTerm := n.replicatedLog.LastIndexAndTerm()
	peers := n.cluster.GetRemoteFollowers(n.id)
	majority := len(n.cluster.allNodes)/2 + 1

	// Never hold the lock while calling other nodes: two candidates calling each other would deadlock.
	n.log("-> Election")
	n.mutex.Unlock()
	nbrOfVotes, highestTerm := n.executeElection(peers, electionTerm, lastLogIndex, lastLogTerm)
	n.mutex.Lock()

	// A reply with a higher term means we are outdated -> step down. See §5.1
	if highestTerm > n.currentTerm {
		n.stepDown(highestTerm)
	}

	// The node may have been stopped, stepped down or started a new term while the lock was released.
	if n.stopped || !n.isCandidate() || n.currentTerm != electionTerm {
		n.log("Election result ignored. State or term changed during the election.")
		return
	}

	// If more than 50% respond with true - The election was won!
	electionWon := nbrOfVotes >= majority
	n.log(fmt.Sprintf("<- Election: %v", electionWon))
	if electionWon {
		n.log("Election won. Now acting as leader.")
		n.switchToLeader()
	} else {
		n.log("Election was not won. Reset election timer.")
		n.statemachine.Next(FOLLOWER)
		n.electionTimer.resetC <- true // try again, split vote or cluster down
	}
}

// executeElection executes a leader election by sending RequestVote to all other nodes in parallel.
// It runs WITHOUT holding the mutex and therefore only uses the given snapshot values.
// It returns the number of votes (including our own) and the highest term seen in the replies.
func (n *Node) executeElection(peers []NodeRPC, term, lastLogIndex, lastLogTerm int) (nbrOfVotes, highestTerm int) {
	var wg sync.WaitGroup
	votes := make([]bool, len(peers))
	terms := make([]int, len(peers))
	wg.Add(len(peers))
	for i, rpcIf := range peers {
		go func(w *sync.WaitGroup, i int, rpcIf NodeRPC) {
			terms[i], votes[i] = rpcIf.RequestVote(term, n.id, lastLogIndex, lastLogTerm)
			w.Done()
		}(&wg, i, rpcIf)
	}
	wg.Wait() // wait until all nodes have voted

	// Count votes
	nbrOfVotes = 1 // candidate votes for itself!
	highestTerm = term
	for i, vote := range votes {
		if vote {
			nbrOfVotes++
		}
		highestTerm = max(highestTerm, terms[i])
	}
	return nbrOfVotes, highestTerm
}

// switchToLeader does the state change from CANDIDATE to LEADER.
func (n *Node) switchToLeader() {
	n.statemachine.Next(LEADER)
	n.heartbeatTimer.resetC <- true
	n.electionTimer.stopC <- true
}

// =====================================================================================================================
// Leader only functions
// =====================================================================================================================

// heartbeatTimeout sends the heartbeat to all other nodes in the cluster.
func (n *Node) heartbeatTimeout() {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	// make shutdown safe
	if n.stopped {
		return
	}

	// the timer may have fired just before this node stepped down
	if n.isNotLeader() {
		n.log("Heartbeat timeout ignored. Node is not LEADER anymore.")
		return
	}

	n.log("-> Heartbeat")

	// Snapshot what we need and release the lock while calling other nodes (see startElectionProcess)
	term := n.currentTerm
	peers := n.cluster.GetRemoteFollowers(n.id)
	n.mutex.Unlock()
	highestTerm := n.sendHeartbeats(peers, term)
	n.mutex.Lock()

	// See §5.1
	if highestTerm > n.currentTerm {
		n.stepDown(highestTerm)
	}

	n.log("<- Heartbeat")
}

// sendHeartbeats sends an empty AppendEntries to all other nodes in parallel.
// It runs WITHOUT holding the mutex and returns the highest term seen in the replies.
func (n *Node) sendHeartbeats(peers []NodeRPC, term int) (highestTerm int) {
	var wg sync.WaitGroup
	terms := make([]int, len(peers))
	wg.Add(len(peers))
	for i, rpcIf := range peers {
		go func(w *sync.WaitGroup, i int, nodeRPC NodeRPC) {
			terms[i], _ = nodeRPC.AppendEntries(term, n.id, 0, 0, nil, 0)
			w.Done()
		}(&wg, i, rpcIf)
	}
	wg.Wait() // wait until all nodes have responded

	highestTerm = term
	for _, t := range terms {
		highestTerm = max(highestTerm, t)
	}
	return highestTerm
}

// stepDown adopts a higher term seen in a request or reply and switches to the follower state. See §5.1
func (n *Node) stepDown(term int) {
	n.currentTerm = term
	n.votedFor = nil // no vote given in the new term yet
	n.switchToFollower()
}

// switchToFollower switches a LEADER or CANDIDATE to the follower state.
func (n *Node) switchToFollower() {
	if n.isLeader() {
		n.heartbeatTimer.stopC <- true
		n.electionTimer.resetC <- true // a follower needs a running election timer
		n.statemachine.Next(FOLLOWER)
	} else if n.isCandidate() {
		n.statemachine.Next(FOLLOWER)
	}
}

// =====================================================================================================================
// Follower RPC - Heartbeat & Replication
// =====================================================================================================================

// AppendEntries implementation is used as heartbeat and log replication.
func (n *Node) AppendEntries(term, leaderID, prevLogIndex, prevLogTerm int, entries []string, leaderCommit int) (currentTerm int, success bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	if n.stopped {
		return n.currentTerm, false // stopped node
	}

	if term < n.currentTerm {
		return n.currentTerm, false // §5.1
	}

	// see 5.1 - If one servers term is smaller than the others, then it updates its current term to the larger value.
	if term > n.currentTerm {
		n.stepDown(term)
	}

	// see 5.2 - a candidate receiving AppendEntries from the leader of its term returns to follower state
	if n.isCandidate() {
		n.switchToFollower()
	}

	// heartbeat received in FOLLOWER -> reset election timer!
	if len(entries) == 0 {
		n.log("Heartbeat received. Reset election timer.")
		n.electionTimer.resetC <- true
	} else {
		// todo: replicate logs
		log.Printf("[%v] AppendEntries replicate logs on Node: %v", n.statemachine.Current(), n.id)
	}

	return n.currentTerm, true
}

// =====================================================================================================================
// Follower RPC - Leader Election
// =====================================================================================================================

// RequestVote is called by candidates to gather votes.
// It returns the current term to update the candidate
// It returns true when the candidate received vote.
func (n *Node) RequestVote(term, candidateID, lastLogIndex, lastLogTerm int) (int, bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	// stopped nodes do not vote
	if n.stopped {
		return n.currentTerm, false // stopped node
	}

	// see RequestVoteRPC receiver implementation 1
	if term < n.currentTerm {
		return n.currentTerm, false
	}
	// see 5.1 - If one servers term is smaller than the others, then it updates its current term to the larger value.
	if term > n.currentTerm {
		n.stepDown(term)
	}
	// see RequestVoteRPC receiver implementation 2 - only one vote per term
	if n.votedFor != nil && *n.votedFor != candidateID {
		return n.currentTerm, false
	}
	// see RequestVoteRPC receiver implementation 2 and 5.4.1 - candidate's log must be at least as up-to-date as ours
	if !n.isLogUpToDate(lastLogIndex, lastLogTerm) {
		return n.currentTerm, false
	}

	n.votedFor = &candidateID
	n.electionTimer.resetC <- true // reset the election timer only when the vote is granted (see 5.2)

	n.log(fmt.Sprintf("RequestVote received from Candidate %v. Vote OK.", candidateID))

	return n.currentTerm, true
}

// isLogUpToDate compares the last entries of the candidate's log and our log. See §5.4.1:
// The log with the later term in the last entry is more up-to-date. If the terms are equal, the longer log wins.
func (n *Node) isLogUpToDate(candidateLastLogIndex, candidateLastLogTerm int) bool {
	lastLogIndex, lastLogTerm := n.replicatedLog.LastIndexAndTerm()
	if candidateLastLogTerm != lastLogTerm {
		return candidateLastLogTerm > lastLogTerm
	}
	return candidateLastLogIndex >= lastLogIndex
}
