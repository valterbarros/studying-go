package channels

import (
	"fmt"
	"testing"
)

// Two goroutines  running ping pong using two channels
// Basically when ping send pong receives and send again
func runPingPong() {
	ping := make(chan int)
	pong := make(chan int)

	go func() {
		for i := range ping {
			fmt.Println("ping", i)
			pong <- i + 1
		}
	}()

	go func() {
		for i := range pong {
			fmt.Println("pong", i)
			ping <- i + 1
		}
	}()

	// It blocks here
	ping <- 1
	fmt.Println(ping)
}

func TestPingPong(t *testing.T) {
	runPingPong()
}
