package eval

import "strings"

func containsAny(ids map[string]bool, expected []string) bool {
	for _, id := range expected {
		if ids[id] {
			return true
		}
	}
	return false
}

func boolContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func keywordCoverage(answer string, keywords []string) float64 {
	if len(keywords) == 0 {
		return 1
	}
	lower := strings.ToLower(answer)
	found := 0
	for _, keyword := range keywords {
		if strings.Contains(lower, strings.ToLower(keyword)) {
			found++
		}
	}
	return float64(found) / float64(len(keywords))
}
