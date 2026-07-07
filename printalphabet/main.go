package main

import "github.com/01-edu/z01"

func main() {
	for h := 'a'; h <= 'z'; h++ {
		z01.PrintRune(h)
	}
	z01.PrintRune('\n')
}
