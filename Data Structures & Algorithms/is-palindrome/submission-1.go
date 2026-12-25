func isPalindrome(s string) bool {
	l, r := 0, len(s) - 1
	runes := []rune(strings.ToLower(s))

	for l < r {
		for l < r && !isAlphaNum(runes[l]) {
			l++
		}
		for r > l && !isAlphaNum(runes[r]) {
			r--
		}
		if runes[l] != runes[r] {
			return false
		}
		l++
		r--
	}

	return true
}

func isAlphaNum(r rune) bool {
	return unicode.IsDigit(r) || unicode.IsLetter(r)
}