package piscine

func NRune(s string, n int) rune {
	count := 1
	for _, letter := range s {

		if count == n {
			return letter
		}
		count++
	}
	return 0
}
