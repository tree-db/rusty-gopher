package rewrite

import "strings"

func Rewrite(text, prefix string) string {
    return strings.Replace(text, "id:", "id:"+prefix, -1)
}
func Lower(text string) string { return strings.ToLower(text) }
