package main

import (
	"context"
	"fmt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := generator(ctx)
	ch2 := generator(ctx)
	for {
		select {
		case v, ok := <-ch1:
			if !ok {
				ch1 = nil
				break
			}
			println("From ch1:", v)
		case v, ok := <-ch2:
			if !ok {
				ch2 = nil
				break
			}
			println("From ch2:", v)
		}

		if ch1 == nil && ch2 == nil {
			break
		}
	}

	fmt.Println("Read from all channels, exiting...")
}

func generator(ctx context.Context) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for i := range 10 {
			select {
			case <-ctx.Done():
				return
			case ch <- i:
			}
		}
	}()

	return ch
}
