package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	items := strings.Fields(str)

	// Count occurrences of each item
	for _, item := range items {
		result[item]++
	}

	return result
}
