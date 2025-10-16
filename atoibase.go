package piscine

func AtoiBase(s string, base string) int64 {
	if !isBaseValid(base) {
		return 0
	}
	var result int64
	baseLen := int64(len(base))
	charValue := make(map[rune]int64)

	for i, char := range base {
		charValue[char] = int64(i)
	}

	for _, char := range s {
		value, exists := charValue[char]
		if !exists {
			return 0
		}
		result = result*baseLen + value
	}

	return result
}
