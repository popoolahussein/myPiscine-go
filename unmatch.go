package piscine

func Unmatch(a []int) int {
	for i := 0; i < len(a); i++ {
		count := 1
		for k := 0; k < len(a); k++ {
			if i != k && a[i] == a[k] {
				count++
			}
		}
		if count%2 != 0 {
			return a[i]
		}
	}
	return -1
}
