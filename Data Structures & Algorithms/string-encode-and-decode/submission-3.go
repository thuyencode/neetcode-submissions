type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	b := new(strings.Builder)
	for _, str := range strs {
		fmt.Fprintf(b, "%d#%s", len(str), str)
	}
	return b.String()
}

func (s *Solution) Decode(encoded string) []string {
	var strs []string

	i := 0
	for i < len(encoded) {
		j := i
		for encoded[j] != '#' {
			j++
		}
		length, _ := strconv.Atoi(string(encoded[i:j]))
		i=j+1
		strs = append(strs, encoded[i:i+length])
		i += length
	}

	return strs
}
