package impl

import (
	"context"
	"fmt"
	"sync"
)

func Producer(ctx context.Context, id int, values []int) <-chan int {

	out := make(chan int)

	go func() {
		defer close(out)

		for _, value := range values {
			select {
			case <-ctx.Done():
				fmt.Printf("Producer %d cancelled\n", id)
				return
			case out <- value:
				fmt.Printf("Producer %d sent %d \n", id, value)
			}
		}
	}()

	return out

}
func FanIn(ctx context.Context, inputs ...<-chan int) <-chan int {
	result := make(chan int)

	var wg sync.WaitGroup

	for _, input := range inputs {
		wg.Add(1)

		go func(ch <-chan int) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case value, ok := <-ch:
					if !ok {
						return
					}
					select {
					case result <- value:
					case <-ctx.Done():
						return
					}
				}
			}
		}(input)
	}
	go func() {
		wg.Wait()
		close(result)
	}()
	return result
}
