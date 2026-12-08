package channels

import (
	"testing"
)

// It returns a Readonly channel
func start() <-chan int {
	// ### Close channel

	// It is possible to close the channel manually
	// It is important when the receiver needs to know when its channel is closed
	// or when channel is used on for range
	var ch chan int
	ch = make(chan int)
	// ch := make(chan int)
	go func() {
		for i := range 10 {
			ch <- i
		}
		close(ch)
	}()

	return ch
}

func TestUsingClose(t *testing.T) {
	ch := start()
	count := 0

	for range ch {
		count++
	}

	if count != 10 {
		t.Errorf("The count is %d and should be 10", count)
	}
}
