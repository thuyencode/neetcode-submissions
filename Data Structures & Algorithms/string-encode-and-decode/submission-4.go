type Solution struct{}

const delimeter = '#'

func (s *Solution) Encode(strs []string) string {
	b := new(strings.Builder)
	for _, str := range strs {
		fmt.Fprintf(b, "%d%c%s", len(str), delimeter, str)
	}
	return b.String()
}

func (s *Solution) Decode(encoded string) []string {
	result, i := []string{}, 0
	
	for i < len(encoded) {
		j := i

		for encoded[j] != delimeter {
			j++
		}

		length, _ := strconv.Atoi(encoded[i:j])
		i = j + 1
		result = append(result, string(encoded[i:i+length]))
		i += length
	}

	return result
}
