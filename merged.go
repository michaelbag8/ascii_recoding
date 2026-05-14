package main

func MergeBanners(base map[rune][]string, priority map[rune][]string) map[rune][]string {
	merged := make(map[rune][]string)
	for k, v := range base {
		merged[k] = v
	}
	for k, v := range priority {
		merged[k] = v
	}
	return merged
}
