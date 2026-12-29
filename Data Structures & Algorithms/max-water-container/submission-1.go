func maxArea(heights []int) int {
	l, r := 0, len(heights) - 1
	maxA := 0

	for l < r {
		area := min(heights[l], heights[r]) * (r - l)
		maxA = max(maxA, area)

		if heights[l] <= heights[r] {
			l++
		} else {
			r--
		}
	}

	return maxA
}
