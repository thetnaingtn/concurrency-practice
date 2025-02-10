package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan string, 6)

	var wg sync.WaitGroup
	wg.Add(6)
	for i := 0; i < 6; i++ {
		go func() {
			defer wg.Done()
			ch <- fmt.Sprintf("Hello from goroutine %d", i)
		}()
	}

	wg.Wait()
	close(ch)
	for str := range ch {
		fmt.Println(str)
	}
}
