package piscine

func Unmatch(a []int) int {
	counts := make(map[int]int)

	for _, v := range a {
		counts[v]++
	}

	for num, c := range counts {
		if c%2 != 0 {
			return num
		}
	}

	return -1
}
