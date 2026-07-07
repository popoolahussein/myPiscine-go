package piscine

func BasicAtoi2(h string) int {
	Bs := []rune(h)
	Cs := []rune(h)
	LenRune := 0
	for i := range Bs {
		i++
		LenRune++
	}
	count := 0
	fin := 0
	c := 0
	for i := 0; i < LenRune; i++ {
		if 48 > Bs[i] || Bs[i] > 57 {
			return 0
			break
		} else {
			Cs[i] = Bs[LenRune-1-i]
			c = 0
			for v := Cs[i]; v >= '0'; v-- {
				c++
				count = Pow(10, i) * (c - 1)
			}
			fin += count
		}
	}
	return fin
}
