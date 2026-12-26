package utils

import (
	"regexp"
	"strings"
)

var (
	matchFirstCap = regexp.MustCompile(`(,)[A-Z][a-z]`)
	matchAllCap   = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

func CamelToSnake(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}-${2}")
	snake = matchAllCap.ReplaceAllString(str, "${1}-${2}")
	return strings.ToLower(snake)
}

func NormalizeString(str string) string {
	return strings.ToLower(strings.TrimSpace(str))
}

func ConvertToInt32Pointer(val int32) *int32 {
	if val == 0 {
		return nil
	}

	return &val
}

func CapitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
