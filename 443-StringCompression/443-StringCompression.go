// Last updated: 27.12.2026, 23:11:28
func compress(chars []byte) int {
    read, write := 0, 0

    for read < len(chars) {
        currentChar := chars[read]
        count := 0

        for read < len(chars) && currentChar == chars[read]{
            read++
            count++
        }

        chars[write] = currentChar

        write++

        if count > 1 {
            sCount := strconv.Itoa(count)
            for i := 0; i < len(sCount); i++ {
                chars[write] = sCount[i]
                write++
            }
        }
    }

    return write
}