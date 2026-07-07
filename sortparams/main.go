package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	comps := os.Args[1:]

	for h := 0; h < len(comps); h++ {
		for i := 0; i < len(comps)-1-h; i++ {
			if comps[i] > comps[i+1] {
				comps[i], comps[i+1] = comps[i+1], comps[i]
			}
		}
	}
	for _, comp := range comps {
		for _, h := range comp {
			z01.PrintRune(h)
		}
		z01.PrintRune('\n')
	}
}
