package piscine

func StrLen(s string) int {
	Astr := []rune(s)
	count := 0
	for h := range Astr {
		h++
		count++
	}
	return count
}
