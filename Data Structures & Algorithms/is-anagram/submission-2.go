func isAnagram(s string, t string) bool {
	if len(s) != len(t){
		return false
	}

	return countRunes(s) == countRunes(t)
}

func countRunes(str string) (count [26]int){
	for _,r := range str {
		count[r-'a']++
	}
	return
}