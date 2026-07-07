package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	// Handle the edge case for 0 immediately
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		return
	}

	// Create a bucket for digits 0-9
	var counts [10]int

	// Extract digits and increment their respective bucket
	for n > 0 {
		counts[n%10]++
		n /= 10
	}

	// Print the digits in ascending order based on their counts
	for digit := 0; digit <= 9; digit++ {
		for counts[digit] > 0 {
			z01.PrintRune(rune(digit + '0'))
			counts[digit]--
		}
	}
}
