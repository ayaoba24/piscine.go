package piscine

func isBaseValid(base string) bool {
	if len(base) < 2 {
		return false
	}
	for _, char := range base {
		if char == '+' || char == '-' {
			return false
		}
	}
	for i := 0; i < len(base); i++ {
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}

func AtoiBase(s string, base string) int {
	if !isBaseValid(base) {
		return 0
	}
	if len(s) == 0 {
		return 0
	}
	result := 0
	baseLen := len(base)
	charValue := make(map[rune]int)
	for i, char := range base {
		charValue[char] = i
	}
	for _, char := range s {
		value, exists := charValue[char]
		if !exists {
			return 0
		}
		if result > (2147483647 / baseLen) {
			return 0
		}
		result = result*baseLen + value
	}

	return result
}
