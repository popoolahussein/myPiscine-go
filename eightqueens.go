package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	const size = 8
	var board [size]int

	var isSafe func(col, row int) bool
	isSafe = func(col, row int) bool {
		for prevCol := 0; prevCol < col; prevCol++ {
			prevRow := board[prevCol]

			if prevRow == row {
				return false
			}

			if abs(prevRow-row) == abs(prevCol-col) {
				return false
			}
		}

		return true
	}

	var solve func(col int)
	solve = func(col int) {
		if col == size {
			for i := 0; i < size; i++ {
				z01.PrintRune(rune(board[i]) + '0')
			}
			z01.PrintRune('\n')
			return
		}

		for row := 1; row <= size; row++ {
			if isSafe(col, row) {
				board[col] = row
				solve(col + 1)
			}
		}
	}

	solve(0)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
