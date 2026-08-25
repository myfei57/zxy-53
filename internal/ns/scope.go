package ns

import (
	"errors"
	"strings"
)

func ValidateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("empty name")
	}
	for _, r := range name {
		if r == ':' || r == '/' || r == '\\' {
			return errors.New("invalid character in name")
		}
	}
	return nil
}
