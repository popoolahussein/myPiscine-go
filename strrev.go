package piscine

func StrRev(h string) string {
	Bs := []rune(h)
	LenRune := 0
	for i := range Bs {
		i++
		LenRune++
	}
	var reverse string
	for i := LenRune - 1; i >= 0; i-- {
		reverse += string(Bs[i])
	}
	return reverse
}
