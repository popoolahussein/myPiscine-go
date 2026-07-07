package piscine

import "github.com/01-edu/z01"

func PrintCombN(n int) {
	if n <= 0 || n >= 10 {
		return
	}

	comb := make([]int, n)
	printComb(comb, 0, 0, n)
	z01.PrintRune('\n')
}

func printComb(comb []int, index, start, n int) {
	if index == n {
		for h := 0; h < n; h++ {
			z01.PrintRune(rune(comb[h] + '0'))
		}

		if comb[0] != 10-n {
			z01.PrintRune(',')
			z01.PrintRune(' ')
		}
		return
	}

	for h := start; h <= 9; h++ {
		comb[index] = h
		printComb(comb, index+1, h+1, n)
	}
}
