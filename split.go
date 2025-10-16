package piscine

func Split(s, sep string) []string {
	if sep == "" {
		// Edge case: if separator is empty string, return each rune as a string
		runes := []rune(s)
		result := make([]string, len(runes))
		for i, r := range runes {
			result[i] = string(r)
		}
		return result
	}

	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			i += len(sep)
			start = i
		} else {
			i++
		}
	}
	// Add last substring after the last separator (or the whole string if no sep)
	result = append(result, s[start:])
	return result
}
