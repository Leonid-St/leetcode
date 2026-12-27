// Last updated: 27.12.2026, 23:09:34
func lemonadeChange(bills []int) bool {
    bankTenBill := 0
    bankFiveBill := 0

    for _, b := range bills {
        if b == 10 {
            if bankFiveBill > 0 {
                bankTenBill++
                bankFiveBill--
            } else {
                return false
            }
        } else if b == 20 {
            if bankTenBill >= 1 && bankFiveBill >= 1 {
                bankTenBill--
                bankFiveBill--
            } else if bankFiveBill >= 3 {
                bankFiveBill -= 3
            } else {
                return false
            }
        } else {
            bankFiveBill++          
        }
        
    }

    return true

}