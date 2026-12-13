package impl

import "fmt"

func Execute() {
	n := 6

	start := Cordinate{row: 1, col: 3}
	target := Cordinate{row: 5, col: 0}

	steps := MinKinghtMoves(n, start, target)

	fmt.Println("Min Steps for Knight: ", steps)
}
