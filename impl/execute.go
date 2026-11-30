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

	ctxFanOut, cancelFanOut := context.WithCancel(context.Background())
	defer cancelFanOut()
	input := GenerateWork(ctxFanOut, []int{1, 2, 3, 4, 5})
	fannedOut := FanOut(ctxFanOut, input, 3)
	// fannedOut1 := FanOut(ctxFanOut, input, 3)
	// fannedOut2 := FanOut(ctxFanOut, input, 3)
	// fannedOut3 := FanOut(ctxFanOut, input, 3)

	// for range input {
	// 	select {
	// 	case value := <-fannedOut1:
	// 		fmt.Println("Fanned Out 1 received: ", value)
	// 	case value := <-fannedOut2:
	// 		fmt.Println("Fanned Out 2 received: ", value)
	// 	case value := <-fannedOut3:
	// 		fmt.Println("Fanned Out 3 received: ", value)
	// 	}
	// }
	for value := range fannedOut {
		fmt.Println("Fanned Out received: ", value)

	}
	fmt.Println("=====Stopping Fan-Out=====")
}
