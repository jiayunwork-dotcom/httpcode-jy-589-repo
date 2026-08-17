package category

import "testing"

func TestClass(t *testing.T) {
	c, ok := Class(404)
	if !ok || c != 4 {
		t.Fatalf("expected class 4 for 404, got %d ok=%v", c, ok)
	}
}

func TestClassInvalid(t *testing.T) {
	if _, ok := Class(99); ok {
		t.Fatalf("expected 99 to be invalid")
	}
	if _, ok := Class(600); ok {
		t.Fatalf("expected 600 to be invalid")
	}
}

func TestIsError(t *testing.T) {
	if !IsError(500) {
		t.Fatalf("expected 500 to be an error")
	}
	if IsError(200) {
		t.Fatalf("expected 200 not to be an error")
	}
}

func TestIsRedirect(t *testing.T) {
	if !IsRedirect(301) {
		t.Fatalf("expected 301 to be a redirect")
	}
	if IsRedirect(200) {
		t.Fatalf("expected 200 not to be a redirect")
	}
}

func TestIsSuccess(t *testing.T) {
	if !IsSuccess(201) {
		t.Fatalf("expected 201 to be success")
	}
	if IsSuccess(404) {
		t.Fatalf("expected 404 not to be success")
	}
}
