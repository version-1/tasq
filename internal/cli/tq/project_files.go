package tq

import "strings"

func kebabKey(value string) string {
	key := strings.ToLower(strings.TrimSpace(value))
	key = invalidKeyChars.ReplaceAllString(key, "-")
	key = strings.Trim(key, "-")
	for strings.Contains(key, "--") {
		key = strings.ReplaceAll(key, "--", "-")
	}
	if len(key) > 64 {
		key = strings.TrimRight(key[:64], "-")
	}
	return key
}
