// Last updated: 27.12.2026, 23:16:05
func generateParenthesis(n int) []string {
   result := make([]string,0)

    var generate func(open, close int, accumulate string)

    generate = func(open, close int, accumulate string) {
        if open == 0 && close == 0 {
            result = append(result,accumulate)
            return
        }

        if open != 0 {
            generate(open - 1, close,accumulate + "(" )
        }
        if close > open {
            generate(open, close - 1,accumulate + ")" )
        }
    } 

    generate(n ,n, "")

    return result
}