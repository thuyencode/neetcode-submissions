func longestConsecutive(nums []int) int {
	numSet := make(map[int]struct{})
	for _, n := range nums {
		numSet[n] = struct{}{}
	}

	longest := 0
	for n := range numSet {
		if _, found := numSet[n - 1]; found {
			continue
		}
		length := 1
		for {
			if _, found := numSet[n + length]; found {
				length++
			} else {
				break
			}
		}
		longest = max(longest, length)
	}

	return longest
}
