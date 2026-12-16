func lengthOfLongestSubstring(s string) int {
	charSet := make(map[byte]struct{})
	l, longest := 0, 0

	for r := range s {
		for {
			if _, found := charSet[s[r]]; found {
				delete(charSet, s[l])
				l++
			} else {
				break
			}
		}
		charSet[s[r]] = struct{}{}
		longest = max(longest, r - l + 1)
	}

	return longest
}
