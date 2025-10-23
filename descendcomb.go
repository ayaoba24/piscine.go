package piscine

func DescendComb() string {
	result := ""

	for first := 99; first >= 1; first-- {
		for second := first - 1; second >= 0; second-- {
			// build "XX YY" string manually
			str := ""
			str += string('0' + rune(first/10))
			str += string('0' + rune(first%10))
			str += " "
			str += string('0' + rune(second/10))
			str += string('0' + rune(second%10))

			result += str

			if !(first == 1 && second == 0) {
				result += ", "
			}
		}
	}

	result += "\n"
	return result
}
