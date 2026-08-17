package describe

import (
	"strings"
	"testing"
)

func TestDescribe(t *testing.T) {
	if got := Describe(404); got != "404 Not Found" {
		t.Fatalf("expected \"404 Not Found\", got %q", got)
	}
}

func TestDescribeUnknown(t *testing.T) {
	if got := Describe(599); got != "599 (5xx)" {
		t.Fatalf("expected \"599 (5xx)\", got %q", got)
	}
}

func TestDescribeWithClass(t *testing.T) {
	if got := DescribeWithClass(404); got != "404 Not Found [Client Error]" {
		t.Fatalf("expected \"404 Not Found [Client Error]\", got %q", got)
	}
	if got := DescribeWithClass(599); got != "599 (5xx) [Server Error]" {
		t.Fatalf("expected \"599 (5xx) [Server Error]\", got %q", got)
	}
}

func TestSearch(t *testing.T) {
	res := Search("not found")
	found := false
	for _, s := range res {
		if s.Code == 404 {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected search for \"not found\" to include 404")
	}
	if len(res) == 0 {
		t.Fatalf("expected at least one search result")
	}
}

func TestSearchByCode(t *testing.T) {
	res := Search("500")
	if len(res) != 1 || res[0].Code != 500 {
		t.Fatalf("expected exactly 500, got %+v", res)
	}
}

func TestSearchCaseInsensitive(t *testing.T) {
	upper := Search("TEAPOT")
	lower := Search("teapot")
	if len(upper) != len(lower) {
		t.Fatalf("search should be case-insensitive")
	}
	if !strings.Contains(lower[0].Reason, "Teapot") {
		t.Fatalf("expected 418 teapot result")
	}
}
