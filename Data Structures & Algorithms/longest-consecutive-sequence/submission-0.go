func longestConsecutive(nums []int) int {
	numSet := make(map[int]struct{})
	for _, n := range nums {
		numSet[n] = struct{}{}
	}

	longest := 0
	for num := range numSet {
		if _, ok := numSet[num - 1]; !ok {
			length := 1

			for {
				if _, ok := numSet[num + length]; ok {
					length++
				} else {
					break
				}
			}

			if length > longest {
				longest = length
			}
		}
	}

	return longest
}
