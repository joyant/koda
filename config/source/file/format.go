package file

import (
	"strings"
)

func format(p string, def string) string {
	if len(def) > 0 {
		return def
	}

	parts := strings.Split(p, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return ""
}
