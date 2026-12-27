// Last updated: 27.12.2026, 23:16:23
func longestCommonPrefix(strs []string) string {
    result := strs[0]

    for i:= 0; i < len(result); i++ {

        for j:=0; j < len(strs); j++ {
            if i >= len(result) {
                break
            }
            if len(strs[j]) < len(result) {
                result = result[:len(strs[j])]
            }
            if len(result) ==0 {
                return ""
            }
            if strs[j][i] != result[i]{
                result = result[:i]
            }
        }
    }

    return result
}