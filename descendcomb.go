package piscine

func DescendComb() string {
	result := ""

	for first := 99; first >= 1; first-- {
		for second := first - 1; second >= 0; second-- {
			result += string('0'+rune(first/10)) + string('0'+rune(first%10)) + " " +
				string('0'+rune(second/10)) + string('0'+rune(second%10))
			if !(first == 1 && second == 0) {
				result += ", "
			}
		}
	}

	result += "\n"
	return result
}
