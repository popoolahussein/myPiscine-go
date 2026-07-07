package piscine

func Rot14(s string) string {
	r := ""
	for p := 0; p < len(s); p++ {
		if s[p] >= 'a' && s[p] <= 'z' {
			r += string((s[p]-'a'+14)%26 + 'a')
		} else if s[p] >= 'A' && s[p] <= 'Z' {
			r += string((s[p]-'A'+14)%26 + 'A')
		} else {
			r += string(s[p])
		}
	}
	return r
}
