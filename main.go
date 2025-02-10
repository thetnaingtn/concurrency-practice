package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})

	go func() {
		for {
			select {
			case <-done:
				return
			default:
				fmt.Println("Repeatedly doing something")
			}
		}
	}()

	// Simulate a long running task
	time.Sleep(1 * time.Minute)
	close(done)

	fmt.Println("Done")

}
