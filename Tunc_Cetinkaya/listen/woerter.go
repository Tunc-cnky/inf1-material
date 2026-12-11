package listen

import "strings"

func WoerterGross(s string) string {
	result := ""

	for i := range s {
		if i == 0 || s[i-1] == ' ' {
			result += strings.ToUpper(string(s[i]))
		} else {
			result += string(s[i])
		}
	}
	return result
}
