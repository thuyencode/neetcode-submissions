func productExceptSelf(nums []int) []int {
	length := len(nums)
	output := make([]int, length)
	pref := make([]int, length)
	post := make([]int, length)

	pref[0], post[length - 1] = nums[0], nums[length - 1]
	
	for i := 1; i < length; i++ {
		pref[i] = nums[i] * pref[i - 1]
	}

	for i := length - 2; i >= 0; i-- {
		post[i] = nums[i] * post[i + 1]
	}

	output[0], output[length - 1] = post[1], pref[length - 2]

	for i := 1; i < length - 1; i++ {
		output[i] = pref[i - 1] * post[i + 1]
	}

	return output
}
