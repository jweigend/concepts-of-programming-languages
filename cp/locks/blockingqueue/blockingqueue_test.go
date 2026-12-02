// Copyright 2018-2026 Johannes Weigend
// Licensed under the Apache License, Version 2.0

package blockingqueue

import (
	"fmt"
	"testing"
	"time"
)

func TestBlockingQueue(t *testing.T) {

	bq := NewBlockingQueue(1)
	done := make(chan bool)

	// slow writer
	go func(bq *BlockingQueue) {
		bq.Put("A")
		time.Sleep(100 * time.Millisecond)
		bq.Put("B")
		time.Sleep(100 * time.Millisecond)
		bq.Put("C")
	}(bq)

	// reader will be blocked
	go func(bq *BlockingQueue) {
		item := bq.Take()
		fmt.Printf("Got %v\n", item)
		item = bq.Take()
		fmt.Printf("Got %v\n", item)
		item = bq.Take()
		fmt.Printf("Got %v\n", item)
		done <- true
	}(bq)

	// block while done
	<-done
}

// EOF OMIT

// TestManyProducersConsumers runs several producers and consumers on a queue
// with capacity 1. With a single condition variable and Signal() a wrong
// goroutine (e.g. a producer instead of a consumer) can be woken up and all
// goroutines end up waiting. Separate conditions (notFull, notEmpty) avoid this.
func TestManyProducersConsumers(t *testing.T) {
	const workers, items = 4, 2000
	bq := NewBlockingQueue(1)
	done := make(chan bool)

	for w := 0; w < workers; w++ {
		go func() {
			for i := 0; i < items; i++ {
				bq.Put(i)
			}
		}()
		go func() {
			for i := 0; i < items; i++ {
				bq.Take()
			}
			done <- true
		}()
	}

	for w := 0; w < workers; w++ {
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("deadlock: producers and consumers are all waiting")
		}
	}
}
