func isValid(s string) bool {
    if len(s) % 2 != 0 { return false }
    
    a := make([]byte, 0, len(s))
    m := map[byte]byte{
        ']': '[', '}': '{', ')': '(',
    }
    for i := 0; i < len(s); i++ {
        if s[i] == '[' || s[i] == '{' || s[i] == '(' {
            a = append(a, s[i])
            continue
        }
        v := m[s[i]]
        if len(a) > 0 && v == a[len(a) - 1] {
            a = a[:len(a) - 1]
            continue
        }
        return false
    }
    return len(a) == 0
}