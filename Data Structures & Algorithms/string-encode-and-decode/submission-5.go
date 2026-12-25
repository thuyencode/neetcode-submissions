type Solution struct{}

const delimiter = '#'

func (s *Solution) Encode(strs []string) string {
	b := new(strings.Builder)
	for _, str := range strs {
		fmt.Fprintf(b, "%d%c%s", len(str), delimiter, str)
	}
	return b.String()
}

func (s *Solution) Decode(encoded string) []string {
	output, i := []string{}, 0
	
	for i < len(encoded) {
		j := i
		for encoded[j] != delimiter {
			j++
		}
		length, _ := strconv.Atoi(encoded[i:j])
		i = j + 1
		output = append(output, encoded[i:i + length])
		i += length
	}

	return output
}
