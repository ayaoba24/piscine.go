package piscine

func LastRune(s string) rune {
	count := '0'

	for _, letter := range s {
		count = letter

	}
	return count
}
