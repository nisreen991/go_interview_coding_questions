package impl

import (
	"context"
	"fmt"
)

func Execute() {
	ch := Generate()

	for i := 0; i < 10; i++ {
		value := <-ch
		fmt.Println("Value: ", value)
	}
	fmt.Println("=====Stopping the generator=====")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := Producer(ctx, 1, []int{1, 2, 3})
	ch2 := Producer(ctx, 2, []int{4, 5, 6})
	merged := FanIn(ctx, ch1, ch2)

	for value := range merged {
		fmt.Println("Received: ", value)
	}

	fmt.Println("=====Stopping Fan-In=====")
}
