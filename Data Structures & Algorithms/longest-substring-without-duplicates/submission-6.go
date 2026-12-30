func lengthOfLongestSubstring(s string) int {
	idxSet := make(map[byte]int)
	l, longest := 0, 0

	for r := range s {
		if idx, found := idxSet[s[r]]; found {
			l = max(l, idx + 1)
		}

		idxSet[s[r]] = r
		longest = max(longest, r - l + 1)
	}

	return longest
}
