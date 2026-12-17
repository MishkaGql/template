package middleware

import (
	"strconv"
	"strings"
)

const (
	PatternPath = "/test/{id}"
)

func GetPath(id int) string {
	return strings.ReplaceAll(PatternPath, "{id}", strconv.Itoa(id))
}
