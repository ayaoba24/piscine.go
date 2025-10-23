package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	for first := 99; first >= 1; first-- {
		for second := first - 1; second >= 0; second-- {
			// create the string "99 98"
			str := ""
			str += string('0' + rune(first/10))
			str += string('0' + rune(first%10))
			str += " "
			str += string('0' + rune(second/10))
			str += string('0' + rune(second%10))

			// print each character
			for _, r := range str {
				z01.PrintRune(r)
			}

			// print ", " unless it's the last combination
			if !(first == 1 && second == 0) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
