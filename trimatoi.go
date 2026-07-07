package piscine

func TrimAtoi(s string) int {
	sign := 1
	result := 0
	foundNumber := false

	for _, char := range s {
		if char == '-' && !foundNumber {
			sign = -1
		}

		if char >= '0' && char <= '9' {
			foundNumber = true
			result = result*10 + int(char-'0')
		}
	}
	return result * sign
}
