// Last updated: 27.12.2026, 23:07:12
func replaceDigits(s string) string {
    bytes := []byte(s)

    for i := 1; i < len(bytes); i = i + 2 {
        bytes[i] = bytes[i - 1] + (bytes[i] - '0')
    }

    return string(bytes)
}