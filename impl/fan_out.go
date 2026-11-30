package impl

import (
	"context"
	"fmt"
	"sync"
)

func GenerateWork(ctx context.Context, work []int) <-chan int {
	input := make(chan int)

	go func() {
		defer close(input)

		for _, w := range work {
			select {
			case <-ctx.Done():
				fmt.Println("Generator cancelled")
				return
			case input <- w:
				fmt.Printf("Generated value %d \n", w)
			}
		}
	}()

	return input
}

func FanOut(ctx context.Context, in <-chan int, workerCount int) []<-chan int {
	out := make([]<-chan int, workerCount)

	var wg sync.WaitGroup

	wg.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		out[i] = make(<-chan int)
		go func() {
			defer wg.Done()

			ch := make(chan int)

			for {
				select {
				case <-ctx.Done():
					return
				case value, ok := <-in:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case ch <- value * 2:
					}
				}
			}
		}()
	}

	// go func() {
	// 	wg.Wait()
	// 	for i := 0; i < workerCount; i++ {
	// 		close(out[i])
	// 	}
	// }()
	return out
}
