/*
start: 1:53pm
idea: HashMap + Sliding Window
t:O(n) s: O(1)
end: 2:13pm
*/

func checkInclusion(s1 string, s2 string) bool {
	if (len(s1) > len(s2)) {
		return false
	}

	if s1== "" && s2 == "" {
		return true
	}

	charMap := make(map[[26]int]bool)

	s1Chars := [26]int{}
	for i:=0; i<len(s1); i++ {
		s1Chars[s1[i]-'a']++
	}
	charMap[s1Chars] = true

	s2Chars := [26]int{}
	i:=0
	for j:=0; j<len(s2); j++ {
		if j >= len(s1) {
			s2Chars[s2[i]-'a']--
			i++
		}
		
		s2Chars[s2[j]-'a']++
		if charMap[s2Chars] {
			return true
		}
	}

	return false
}
