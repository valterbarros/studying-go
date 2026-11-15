package channels

import (
	"fmt"
	"testing"
	"time"
)

// This is an example that don't fit inside samples/*
// Basically I have two channels, and want to "select" both to run
func run() {
	// ### The select
	c4 := make(chan int)
	c5 := make(chan int)
	go func() {
		time.Sleep(time.Second * 5)
		c4 <- 1
	}()

	go func() {
		c5 <- 2
	}()

	// With select is possible to run data from many channels
	// For each interaction a channel is selected if a channel is waiting that is just skipped
	// if all channel is waiting the for is got in "sleep mode"
	for {
		fmt.Println("Inside loop")
		select {
		case <-c4:
			fmt.Println("c4 run")
		case <-c5:
			fmt.Println("c5 run")
		// Since goroutine are sleep add a timeout
		case <-time.After(time.Second * 10):
			return
		}
	}

	// The c5 would wait for c4 Sleep to execute
	// <-c4
	// fmt.Println("c4 run")
	// <-c5
	// fmt.Println("c5 run")
}

func TestChannelWithSelect(t *testing.T) {
	// test parallel
	t.Parallel()
	run()
}
