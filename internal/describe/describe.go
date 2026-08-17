// Package describe renders HTTP status codes as human-readable strings.
package describe

import (
	"fmt"
	"strconv"
	"strings"

	"httpcode/internal/category"
	"httpcode/internal/codes"
)

// Describe renders code as "CODE REASON" when known, otherwise as
// "CODE (Nxx)" using its class.
func Describe(code int) string {
	if s, ok := codes.Lookup(code); ok {
		return fmt.Sprintf("%d %s", s.Code, s.Reason)
	}
	c, ok := category.Class(code)
	if !ok {
		return fmt.Sprintf("%d (unknown)", code)
	}
	return fmt.Sprintf("%d (%dxx)", code, c)
}

// DescribeWithClass renders code as "CODE REASON [ClassName]" when known,
// otherwise as "CODE (Nxx) [ClassName]".
func DescribeWithClass(code int) string {
	cls := className(code)
	if s, ok := codes.Lookup(code); ok {
		return fmt.Sprintf("%d %s [%s]", s.Code, s.Reason, cls)
	}
	c, ok := category.Class(code)
	if !ok {
		return fmt.Sprintf("%d (unknown)", code)
	}
	return fmt.Sprintf("%d (%dxx) [%s]", code, c, cls)
}

func className(code int) string {
	switch {
	case category.IsInformational(code):
		return "Informational"
	case category.IsSuccess(code):
		return "Success"
	case category.IsRedirect(code):
		return "Redirection"
	case category.IsClientError(code):
		return "Client Error"
	case category.IsServerError(code):
		return "Server Error"
	default:
		return "Unknown"
	}
}

// Search returns known statuses whose reason phrase, description, or code
// contains q (case-insensitive).
func Search(q string) []codes.Status {
	q = strings.ToLower(q)
	var out []codes.Status
	for _, s := range codes.All() {
		if strings.Contains(strings.ToLower(s.Reason), q) ||
			strings.Contains(strings.ToLower(s.Description), q) ||
			strings.Contains(strconv.Itoa(s.Code), q) {
			out = append(out, s)
		}
	}
	return out
}
