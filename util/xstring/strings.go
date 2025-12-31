package xstring

import (
	"strings"
	"unicode"
)

func UrlNormalizeId(url string) string {
	if len(url) == 0 {
		return ""
	}

	segments := strings.Split(url, "/")
	for i, item := range segments {
		if IsDigits(item) {
			segments[i] = "{$id}"
		}
	}
	return strings.Join(segments, "/")
}

func IsDigits(s string) bool {
	if len(s) == 0 {
		return false
	}

	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}
