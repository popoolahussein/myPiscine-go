package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]

	if len(args) < 1 {
		z01.PrintRune('\n')
		return
	}

	var vowels []rune
	for _, arg := range args {
		for _, char := range arg {
			if isVowel(char) {
				vowels = append(vowels, char)
			}
		}
	}

	vowelIndex := len(vowels) - 1

	for i, arg := range args {
		for _, char := range arg {
			if isVowel(char) {

				z01.PrintRune(vowels[vowelIndex])
				vowelIndex--
			} else {
				z01.PrintRune(char)
			}
		}

		if i < len(args)-1 {
			z01.PrintRune(' ')
		}
	}

	z01.PrintRune('\n')
}
