package validate

import (
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"
)

var (
	ErrEmail    = errors.New("a valid email is required")
	ErrPhone    = errors.New("a valid international phone number is required (E.164, e.g. +96171234567)")
	ErrDOB      = errors.New("date of birth is required (YYYY-MM-DD)")
	ErrDOBFuture = errors.New("date of birth cannot be in the future")
	ErrUsername = errors.New("username must be 3-32 characters (letters, numbers, underscore)")
	ErrPassword = errors.New("password must be at least 8 characters")
	ErrFullName = errors.New("full name is required")
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,32}$`)

func Username(v string) error {
	if !usernameRe.MatchString(v) {
		return ErrUsername
	}
	return nil
}

func Password(v string) error {
	if len(v) < 8 {
		return ErrPassword
	}
	return nil
}

func Email(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return ErrEmail
	}
	addr, err := mail.ParseAddress(v)
	if err != nil || addr.Address != v {
		return ErrEmail
	}
	return nil
}

// PhoneE164 parses and returns canonical E.164 (+...).
func PhoneE164(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", ErrPhone
	}
	num, err := phonenumbers.Parse(v, "")
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", ErrPhone
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}

func DateOfBirth(v string) (*time.Time, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil, ErrDOB
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return nil, ErrDOB
	}
	if t.After(time.Now()) {
		return nil, ErrDOBFuture
	}
	return &t, nil
}

func FullName(v string) error {
	if strings.TrimSpace(v) == "" {
		return ErrFullName
	}
	return nil
}
