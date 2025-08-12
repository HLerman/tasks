package task

import (
    "regexp"
    "strings"
    "unicode"

    "golang.org/x/text/unicode/norm"
)

func NormalizeName(s string) string {
    s = strings.ToLower(s)
    s = norm.NFD.String(s)
    sb := strings.Builder{}
    for _, r := range s {
        if unicode.Is(unicode.Mn, r) {
            continue
        }
        sb.WriteRune(r)
    }
    s = sb.String()
    s = strings.ReplaceAll(s, " ", "_")
    re := regexp.MustCompile(`[^a-z0-9_]+`)
    s = re.ReplaceAllString(s, "")
    return s
}
