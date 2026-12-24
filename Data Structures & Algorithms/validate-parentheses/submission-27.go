func isValid(s string) bool {
    stack := make([]byte, len(s))
	cursor := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '[' || ch == '(' || ch == '{' {
			stack[cursor] = ch
			cursor++
			continue
		}

		if cursor == 0 { 
			return false
		}
		prev := stack[cursor - 1]
		if (ch == ']'  &&  prev == '[') || (ch == ')'  &&  prev == '(' ) || (ch == '}'  &&  prev == '{') {
			cursor--
			continue
		} else { 
			return false
		}
	}
	return cursor == 0
}
