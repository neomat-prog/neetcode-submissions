func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	count := [26]byte{}
	for i := range s {
		count[s[i]-'a']++
		count[t[i]-'a']--
	}

	for _, c := range count {
		if c != 0 {
			return false
		}
	}
	return true
}
