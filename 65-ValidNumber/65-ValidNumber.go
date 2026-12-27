// Last updated: 27.12.2026, 23:15:07
import "regexp"
func isNumber(s string) bool {
    var numRegex = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)
    
    return numRegex.MatchString(s)
}