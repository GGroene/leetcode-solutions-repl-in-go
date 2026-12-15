package exercises

func CoinChange(coins []int, amount int) int {
	if len(coins) == 0 || amount < 0 {
		return -1
	}
	if amount == 0 {
		return 0
	}
	tab := make([]int, amount+1)
	for i := range amount {
		tab[i+1] = amount + 1
		for _, v := range coins {
			if i+1-v >= 0 {
				tab[i+1] = min(tab[i+1], 1+tab[i+1-v])
			}
		}
	}
	if tab[amount] > amount {
		return -1
	} else {
		return tab[amount]
	}
}
