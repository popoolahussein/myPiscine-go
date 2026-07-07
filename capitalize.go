package piscine

func Capitalize(s string) string {
	result := ""
	newword := true

	for i := 0; i < len(s); i++ {
		c := s[i]

		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			if newword {
				if c >= 'a' && c <= 'z' {
					c = c - 32
				}
				newword = false
			} else {
				if c >= 'A' && c <= 'Z' {
					c = c + 32
				}
			}
		} else {
			newword = true
		}
		result += string(c)
	}
	return result
}
