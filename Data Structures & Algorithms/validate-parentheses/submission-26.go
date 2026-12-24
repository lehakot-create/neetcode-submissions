func isValid(s string) bool {
    a := make([]byte, len(s))
	cursor := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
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
	return cursor == 0
}
