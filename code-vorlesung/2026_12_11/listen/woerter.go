package listen

func WoerterGross(s string) string {
	result := ""

	for i := range s {
		if i == 0 || s[i-1] == ' ' {
			result += string(MyToUpper(s[i]))
		} else {
			result += string(s[i])
		}
	}

	return result
}

func MyToUpper(s byte) byte {
	if s >= 'a' && s <= 'z' {
		return s - ('a' - 'A')
	}
	return s
}
