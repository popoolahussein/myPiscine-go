package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := make(map[string]int)

	if len(str) == 0 {
		summary[""] = 1
		return summary
	}

	var currentItem []rune

	for _, r := range str {
		if r == ' ' {
			summary[string(currentItem)]++
			currentItem = nil
		} else {
			currentItem = append(currentItem, r)
		}
	}

	summary[string(currentItem)]++

	return summary
}
