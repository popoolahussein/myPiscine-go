package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	comps := os.Args[1:]
	upper := false
	start := 0

	if len(comps) == 0 {
		return
	}

	if comps[0] == "--upper" {
		upper = true
		start = 1
	}

	for i := start; i < len(comps); i++ {
		n := atoi(comps[i])

		if n >= 1 && n <= 26 {
			if upper {
				z01.PrintRune(rune('A' + n - 1))
			} else {
				z01.PrintRune(rune('a' + n - 1))
			}
		} else {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}

func atoi(s string) int {
	n := 0

	if s == "" {
		return 0
	}

	for _, h := range s {
		if h < '0' || h > '9' {
			return 0
		}
		n = n*10 + int(h-'0')
	}
	return n
}
