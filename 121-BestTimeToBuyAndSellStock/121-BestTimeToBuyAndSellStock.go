// Last updated: 27.12.2026, 23:14:06
func maxProfit(prices []int) int {
    buy_price := prices[0]
    profit := 0
    for _, price:= range prices[1:] {
        if price - buy_price > profit {
            profit = price - buy_price
        }

        if price < buy_price {
            buy_price  = price
        }
    } 

    return profit
}