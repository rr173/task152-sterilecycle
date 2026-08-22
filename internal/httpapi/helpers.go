package httpapi

import "strings"

func split(path, prefix string) []string {
	rest := strings.TrimPrefix(path, prefix)
	if rest == path || rest == "" {
		return nil
	}
	return strings.Split(rest, "/")
}
