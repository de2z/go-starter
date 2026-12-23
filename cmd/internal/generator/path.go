package generator

import "strings"

func targetPath(src, tmpl string) (dst string, ok bool) {
	if rest, ok := strings.CutPrefix(src, "templates/"+tmpl+"/"); ok {
		return rest, true
	}
	if strings.HasPrefix(src, "migrations/") {
		return "", false
	}
	if strings.HasPrefix(src, "templates/") {
		return "", false
	}
	return src, true
}
