package piscine

func isWhiteSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n'
}

func SplitWhiteSpaces(s string) []string {
	var words []string
	start := -1
	runes := []rune(s)

	for i, r := range runes {
		if isWhiteSpace(r) {
			if start != -1 {
				words = append(words, string(runes[start:i]))
				start = -1
			}
		} else {
			if start == -1 {
				start = i
			}
		}
	}
	// Capture last word if string didn't end with whitespace
	if start != -1 {
		words = append(words, string(runes[start:]))
	}
	return words
}
