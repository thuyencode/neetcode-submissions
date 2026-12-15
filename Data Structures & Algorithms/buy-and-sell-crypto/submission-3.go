func maxProfit(prices []int) int {
	l, r, maxP := 0, 1, 0

	for r < len(prices) {
		if prices[l] < prices[r] {
			profit := prices[r] - prices[l]
			maxP = max(maxP, profit)
		} else {
			l = r
		}
		r++
	}

	return maxP
}
