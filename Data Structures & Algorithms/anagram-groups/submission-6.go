func groupAnagrams(strs []string) [][]string {
	sortString := func(s string) string {
		b := []byte(s)
		sort.Slice(b, func(i, j int) bool {
			return b[i] < b[j]
		})
		return string(b)
	}

	groups := make(map[string][]string)
	for _, word := range strs {
		lower := strings.ToLower(word)
		key := sortString(lower)
		groups[key] = append(groups[key], word)
	}

	result := make([][]string, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}
	return result
}
