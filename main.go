package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"httpcode/internal/category"
	"httpcode/internal/codes"
	"httpcode/internal/describe"
)

func usage() {
	fmt.Fprintln(os.Stderr, "usage: httpcode <command> [args]")
	fmt.Fprintln(os.Stderr, "commands:")
	fmt.Fprintln(os.Stderr, "  lookup <CODE>            reason phrase and description")
	fmt.Fprintln(os.Stderr, "  class  <CODE>            class (1xx-5xx) and name")
	fmt.Fprintln(os.Stderr, "  search <QUERY>           statuses matching a phrase or code")
	fmt.Fprintln(os.Stderr, "  list   [class]           all known statuses, optional class 1-5")
}

// reorderArgs moves every flag (tokens starting with '-') to the front.
func reorderArgs(args []string) []string {
	var flags, pos []string
	for _, a := range args {
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
		} else {
			pos = append(pos, a)
		}
	}
	return append(flags, pos...)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	cmd := args[0]
	rest := reorderArgs(args[1:])
	var err error
	switch cmd {
	case "lookup":
		err = cmdLookup(rest)
	case "class":
		err = cmdClass(rest)
	case "search":
		err = cmdSearch(rest)
	case "list":
		err = cmdList(rest)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func cmdLookup(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: httpcode lookup <CODE>")
	}
	code, err := strconv.Atoi(rest[0])
	if err != nil {
		return fmt.Errorf("invalid code %q: %v", rest[0], err)
	}
	if s, ok := codes.Lookup(code); ok {
		fmt.Printf("%d %s\n", s.Code, s.Reason)
		fmt.Println(s.Description)
		return nil
	}
	fmt.Println(describe.Describe(code))
	return nil
}

func cmdClass(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: httpcode class <CODE>")
	}
	code, err := strconv.Atoi(rest[0])
	if err != nil {
		return fmt.Errorf("invalid code %q: %v", rest[0], err)
	}
	c, ok := category.Class(code)
	if !ok {
		return fmt.Errorf("code %d is out of range (100-599)", code)
	}
	fmt.Printf("%d\t%dxx\t%s\n", code, c, classNameOf(code))
	return nil
}

func classNameOf(code int) string {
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

func cmdSearch(rest []string) error {
	if len(rest) != 1 {
		return fmt.Errorf("usage: httpcode search <QUERY>")
	}
	for _, s := range describe.Search(rest[0]) {
		fmt.Printf("%d %s\n", s.Code, s.Reason)
	}
	return nil
}

func cmdList(rest []string) error {
	filter := 0
	if len(rest) == 1 {
		c, err := strconv.Atoi(rest[0])
		if err != nil || c < 1 || c > 5 {
			return fmt.Errorf("class must be 1-5")
		}
		filter = c
	}
	for _, s := range codes.All() {
		if filter != 0 {
			c, _ := category.Class(s.Code)
			if c != filter {
				continue
			}
		}
		fmt.Printf("%d %s\n", s.Code, s.Reason)
	}
	return nil
}
