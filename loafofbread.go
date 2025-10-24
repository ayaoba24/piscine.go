package piscine

func LoafOfBread(str string) string {
	clean := ""
	for _, ch := range str {
		if ch != ' ' {
			clean += string(ch)
		}
	}

	if len(clean) < 5 {
		return "Invalid Output\n"
	}

	result := ""
	count := 0

	for i, ch := range clean {
		result += string(ch)
		count++
		if count == 5 {
			if i+1 < len(clean) {
				i++
			}
			result += " "
			count = 0
		}
	}

	for len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
