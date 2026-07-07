package piscine

func getVal(c rune, base string) int {
	for i, r := range base {
		if r == c {
			return i
		}
	}
	return -1
}

func ConvertBase(nbr, baseFrom, baseTo string) string {
	lenFrom := len(baseFrom)
	lenTo := len(baseTo)

	decimalValue := 0
	for _, char := range nbr {
		val := getVal(char, baseFrom)
		decimalValue = decimalValue*lenFrom + val
	}

	if decimalValue == 0 {
		return string(baseTo[0])
	}

	var resultRunes []rune
	for decimalValue > 0 {
		remainder := decimalValue % lenTo
		resultRunes = append([]rune{rune(baseTo[remainder])}, resultRunes...)
		decimalValue = decimalValue / lenTo
	}

	return string(resultRunes)
}
