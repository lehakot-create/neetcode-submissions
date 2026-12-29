func maxProfit(prices []int) int {
	if len(prices) == 0 {
		return 0
	}

	profit := 0
	minPrice := prices[0]
	for _, v := range prices[1:] {
		if v-minPrice > profit {
			profit = v - minPrice
		}
		if v < minPrice {
			minPrice = v
		}
	}
	return profit
}