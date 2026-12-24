func isValid(s string) bool {
    a := make([]rune, len(s))
	cursor := 0
	for _, ch := range s {
		if ch == '[' || ch == '(' || ch == '{' {
			a[cursor] = ch
			cursor++
			continue
		}

		if cursor == 0 { 
			return false
		}
		prev := a[cursor - 1]
		if (ch == ']'  &&  prev == '[') || (ch == ')'  &&  prev == '(' ) || (ch == '}'  &&  prev == '{') {
			cursor--
			continue
		} else { 
			return false
		}
	}
	if cursor != 0 { return false }
	return true
}
