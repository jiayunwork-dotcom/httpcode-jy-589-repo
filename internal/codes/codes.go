// Package codes holds a table of common HTTP status codes.
package codes

import "sort"

// Status describes a single HTTP status code.
type Status struct {
	Code        int
	Reason      string
	Description string
}

var byCode = map[int]Status{
	100: {100, "Continue", "The server has received the request headers and the client should proceed to send the request body."},
	101: {101, "Switching Protocols", "The server is switching protocols as requested by the client."},
	200: {200, "OK", "The request succeeded."},
	201: {201, "Created", "The request succeeded and a new resource was created."},
	202: {202, "Accepted", "The request has been accepted for processing, but is not complete."},
	204: {204, "No Content", "The server successfully processed the request and is not returning content."},
	206: {206, "Partial Content", "The server is delivering only part of the resource due to a range header."},
	301: {301, "Moved Permanently", "The resource has been moved permanently to a new URI."},
	302: {302, "Found", "The resource resides temporarily under a different URI."},
	304: {304, "Not Modified", "The resource has not been modified since the version specified by the request headers."},
	307: {307, "Temporary Redirect", "The request should be repeated with another URI, keeping the method."},
	308: {308, "Permanent Redirect", "The request and future requests should be repeated with another URI."},
	400: {400, "Bad Request", "The server could not understand the request due to invalid syntax."},
	401: {401, "Unauthorized", "Authentication is required and has failed or not been provided."},
	403: {403, "Forbidden", "The client does not have access rights to the content."},
	404: {404, "Not Found", "The server cannot find the requested resource."},
	405: {405, "Method Not Allowed", "The request method is known but not supported by the target resource."},
	408: {408, "Request Timeout", "The server timed out waiting for the request."},
	409: {409, "Conflict", "The request conflicts with the current state of the resource."},
	410: {410, "Gone", "The resource is no longer available and will not be available again."},
	413: {413, "Payload Too Large", "The request entity is larger than limits defined by the server."},
	418: {418, "I'm a Teapot", "The server refuses the attempt to brew coffee with a teapot."},
	422: {422, "Unprocessable Entity", "The request was well-formed but had semantic errors."},
	429: {429, "Too Many Requests", "The user has sent too many requests in a given amount of time."},
	451: {451, "Unavailable For Legal Reasons", "The resource is unavailable due to legal demands."},
	500: {500, "Internal Server Error", "The server encountered an unexpected condition."},
	501: {501, "Not Implemented", "The server does not support the functionality required."},
	502: {502, "Bad Gateway", "The server received an invalid response from an upstream server."},
	503: {503, "Service Unavailable", "The server is not ready to handle the request."},
	504: {504, "Gateway Timeout", "The upstream server failed to send a request in time."},
	505: {505, "HTTP Version Not Supported", "The server does not support the HTTP version used."},
}

// Lookup returns the Status for a code. The boolean is false when the code
// is not in the table.
func Lookup(code int) (Status, bool) {
	s, ok := byCode[code]
	return s, ok
}

// All returns every known status sorted by code. The result is never nil.
func All() []Status {
	out := make([]Status, 0, len(byCode))
	for _, s := range byCode {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}
