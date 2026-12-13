/*
Given a square chessboard of n x n size. the position of the knight
and the position of a target are given and we need to find
out the minimum steps a knight will take to reach the target position

knight position (1,3)
target position (5,0)
output : 3
(1,3) to (5,0)
steps -> (1,3) -> (3,4) -> (4,2) -> (5,0)

Solution - Use graph and BFS */

package impl

type Cordinate struct {
	row, col int
}

type Pair struct {
	steps    int
	position Cordinate
}

func MinKinghtMoves(n int, start, target Cordinate) int {

	drow := []int{-2, -2, 2, 2, -1, -1, 1, 1}
	dcol := []int{-1, 1, -1, 1, -2, 2, -2, 2}

	visited := make([][]bool, n)

	for i := range n {
		visited[i] = make([]bool, n)
	}

	queue := []Pair{{
		steps:    0,
		position: start,
	}}

	visited[start.row][start.col] = true

	for len(queue) > 0 {
		node := queue[0]

		queue = queue[1:]

		if node.position.row == target.row && node.position.col == target.col {
			return node.steps
		}

		for i := range 8 {
			nrow := node.position.row + drow[i]
			ncol := node.position.col + dcol[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < n && !visited[nrow][ncol] {
				visited[nrow][ncol] = true
				queue = append(queue, Pair{
					steps: node.steps + 1,
					position: Cordinate{
						row: nrow,
						col: ncol,
					},
				})
			}
		}
	}
	return -1
}
