package main

import (
	"fmt"
	"sync"
)

func main() {
	ch := make(chan int, 10)
	var wg sync.WaitGroup
	wg.Add(2)

	go generator(&wg, ch)
	go generator(&wg, ch)

	go func() {
		wg.Wait()
		close(ch)
	}()

	for v := range ch {
		fmt.Println("Printed: ", v)
	}
}

func generator(wg *sync.WaitGroup, ch chan<- int) {
	defer wg.Done()
	for i := range 10 {
		ch <- i
	}
}
