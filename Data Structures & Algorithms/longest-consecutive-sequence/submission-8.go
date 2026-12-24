func longestConsecutive(nums []int) int {
	numSet := make(map[int]struct{})
	longest := 0

	for _, n := range nums {
		numSet[n] = struct{}{}
	}

	for n := range numSet {
		if _, found := numSet[n - 1]; !found {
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
	}

	return longest
}
