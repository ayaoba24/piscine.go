package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	word := ""
	for _, ch := range str {
		// Treat both spaces and tabs/newlines as separators
		if ch == ' ' || ch == '\t' || ch == '\n' {
			// only count if the word isn't empty
			if word != "" {
				result[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	// handle the last word if string doesn't end with space
	if word != "" {
		result[word]++
	}

	return result
}
