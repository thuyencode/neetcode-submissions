func maxProfit(prices []int) int {
	l, r := 0, 1
	maxP := 0

	for r < len(prices) {
		p := prices[r] - prices[l]
		maxP = max(maxP, p)

		if prices[l] > prices[r] {
			l = r
		}

		r++
	}

	return maxP
}
