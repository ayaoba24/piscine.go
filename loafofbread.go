package piscine

func LoafOfBread(str string) string {
	clean := 0

	// Count non-space characters
	for _, ch := range str {
		if ch != ' ' {
			clean++
		}
	}

	// Example check: if there are no non-space characters
	if clean == 0 {
		return "Invalid Output\n"
	}

	// If string is valid, return it unchanged (or process it later)
	return str
}


