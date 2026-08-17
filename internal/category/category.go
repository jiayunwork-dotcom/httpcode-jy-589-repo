// Package category classifies HTTP status codes by their class (1xx-5xx).
package category

// Class returns the class (hundreds digit) of a status code. It returns
// false for codes outside the 100-599 range.
func Class(code int) (int, bool) {
	if code < 100 || code > 599 {
		return 0, false
	}
	return code / 100, true
}

// IsInformational reports whether code is in the 1xx class.
func IsInformational(code int) bool {
	c, ok := Class(code)
	return ok && c == 1
}

// IsSuccess reports whether code is in the 2xx class.
func IsSuccess(code int) bool {
	c, ok := Class(code)
	return ok && c == 2
}

// IsRedirect reports whether code is in the 3xx class.
func IsRedirect(code int) bool {
	c, ok := Class(code)
	return ok && c == 3
}

// IsClientError reports whether code is in the 4xx class.
func IsClientError(code int) bool {
	c, ok := Class(code)
	return ok && c == 4
}

// IsServerError reports whether code is in the 5xx class.
func IsServerError(code int) bool {
	c, ok := Class(code)
	return ok && c == 5
}

// IsError reports whether code is a client or server error (4xx or 5xx).
func IsError(code int) bool {
	return IsClientError(code)
}
