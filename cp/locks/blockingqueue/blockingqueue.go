// Copyright 2018-2026 Johannes Weigend, copied from Johannes Siedersleben
// Licensed under the Apache License, Version 2.0

// Package blockingqueue contains a blocking FIFO container.
package blockingqueue

import "sync"

// BlockingQueue is a FIFO container with a fixed capacity.
// It blocks a reader when it is empty and a writer when it is full.
type BlockingQueue struct {
	m        sync.Mutex
	notEmpty *sync.Cond // signaled when an item was put (waiting readers)
	notFull  *sync.Cond // signaled when an item was taken (waiting writers)
	data     []interface{}
	capacity int
}

// NewBlockingQueue constructs a BlockingQueue with a given capacity.
func NewBlockingQueue(capacity int) *BlockingQueue {
	q := new(BlockingQueue)
	q.notEmpty = sync.NewCond(&q.m)
	q.notFull = sync.NewCond(&q.m)
	q.capacity = capacity
	return q
}

// A1 OMIT

// Put puts an item in the queue and blocks if the queue is full.
func (q *BlockingQueue) Put(item interface{}) {
	q.m.Lock()
	defer q.m.Unlock()

	for q.isFull() {
		q.notFull.Wait()
	}
	q.data = append(q.data, item)
	q.notEmpty.Signal()
}

// Take takes an item from the queue and blocks if the queue is empty.
func (q *BlockingQueue) Take() interface{} {
	q.m.Lock()
	defer q.m.Unlock()

	for q.isEmpty() {
		q.notEmpty.Wait()
	}
	result := q.data[0]
	q.data = q.data[1:len(q.data)]
	q.notFull.Signal()
	return result
}

// A2 OMIT

// isFull returns true if the capacity is reached.
func (q *BlockingQueue) isFull() bool {
	return len(q.data) == q.capacity
}

// isEmpty returns true if there are no elements in the queue.
func (q *BlockingQueue) isEmpty() bool {
	return len(q.data) == 0
}
