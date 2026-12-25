package computer

import (
	"errors"
	"strings"
)

type Name struct {
	Current string `json:"current"`
	Pending string `json:"pending,omitempty"`
}

const maxLen = 15

var errAdmin = errors.New("Proprius must be open as administrator")

func Validate(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", errors.New("type a name")
	case len(s) > maxLen:
		return "", errors.New("use at most 15 characters")
	case s[0] == '-' || s[len(s)-1] == '-':
		return "", errors.New("the name cannot start or end with a hyphen")
	}
	digits := true
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '-':
			digits = false
		default:
			return "", errors.New("use only plain letters, digits and hyphens")
		}
	}
	if digits {
		return "", errors.New("the name cannot be only digits")
	}
	return s, nil
}

func pending(current, next string) Name {
	n := Name{Current: current}
	if next != "" && !strings.EqualFold(next, current) {
		n.Pending = next
	}
	return n
}
