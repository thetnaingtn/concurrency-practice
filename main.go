package main

import (
	"fmt"
	"time"
)

func doWork(done <-chan any, strs <-chan string) <-chan any {
	terminate := make(chan any)
	go func() {
		defer close(terminate)
		defer fmt.Println("doWork exited")
		for {
			select {
			case s := <-strs:
				fmt.Printf("received: %s\n", s)
			case <-done:
				return
			}
		}
	}()

	return terminate
}

func main() {

	done := make(chan any)
	terminate := doWork(done, nil)

	time.Sleep(1 * time.Second)
	close(done)
	<-terminate
	fmt.Println("main exited")
}
