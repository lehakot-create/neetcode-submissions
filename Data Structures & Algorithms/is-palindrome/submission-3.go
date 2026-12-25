func isPalindrome(s string) bool {
	first, last := 0, len(s) - 1
	for first < last {
        a, b := rune(s[first]), rune(s[last])
        if unicode.IsLetter(a) || unicode.IsDigit(a) {
            a = unicode.ToLower(a)
        } else {
            first++
            continue
        }
        
        if unicode.IsLetter(b) || unicode.IsDigit(b) {
            b = unicode.ToLower(b)
        } else {
            last--
            continue
        }

		if a != b {
			return false
		}
		first++
		last--
	}
	return true
}