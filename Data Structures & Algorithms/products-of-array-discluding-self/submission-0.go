func productExceptSelf(nums []int) []int {
	prefix := make([]int, len(nums))
	postfix := make([]int, len(nums))
	output := make([]int, len(nums))

	for i, n := range nums {
		if i == 0 {
			prefix[i] = n
			continue
		}
		prefix[i] = prefix[i - 1] * n
	}

	for i := len(nums) - 1; i >= 0; i-- {
		if i == len(nums) - 1 {
			postfix[i] = nums[i]
			continue
		}
		postfix[i] = postfix[i + 1] * nums[i]
	}

	for i, _ := range nums {
		if i == 0 {
			output[i] = postfix[i + 1]
			continue
		}
		if i == len(nums) - 1 {
			output[i] = prefix[i - 1]
			continue
		}
		output[i] = prefix[i - 1] * postfix[i + 1]
	}

	return output
}
