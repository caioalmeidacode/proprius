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

var errAdmin = errors.New("o Proprius precisa estar aberto como administrador")

func Validate(s string) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "":
		return "", errors.New("digite um nome")
	case len(s) > maxLen:
		return "", errors.New("use no máximo 15 caracteres")
	case s[0] == '-' || s[len(s)-1] == '-':
		return "", errors.New("o nome não pode começar nem terminar com hífen")
	}
	digits := true
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '-':
			digits = false
		default:
			return "", errors.New("use só letras sem acento, números e hífen")
		}
	}
	if digits {
		return "", errors.New("o nome não pode ter só números")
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
