package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	word := ""
	for _, ch := range str {
		if ch == ' ' {
			if word != "" { // only count if word is not empty
				result[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	// handle the last word if there’s no trailing space
	if word != "" {
		result[word]++
	}

	return result
}
