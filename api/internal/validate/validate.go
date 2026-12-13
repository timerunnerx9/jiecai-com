package validate

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const (
	MinPassword = 8
	MaxName     = 100
	MaxPhone    = 40
	MaxCity     = 100
	MaxEmail    = 254
)

var (
	ErrPasswordTooShort = errors.New("password too short")
	ErrInvalidEmail     = errors.New("invalid email")
	ErrInvalidState     = errors.New("invalid state")
	ErrNameTooLong      = errors.New("name too long")
	ErrPhoneTooLong     = errors.New("phone too long")
	ErrCityTooLong      = errors.New("city too long")
	ErrEmailTooLong     = errors.New("email too long")
)

// Password enforces the minimum length (after the caller has required a non-empty value).
func Password(pw string) error {
	if utf8.RuneCountInString(pw) < MinPassword {
		return ErrPasswordTooShort
	}
	return nil
}

// Email checks format when non-empty. Empty is allowed (optional fields).
func Email(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if utf8.RuneCountInString(s) > MaxEmail {
		return ErrEmailTooLong
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return ErrInvalidEmail
	}
	return nil
}

// Name checks length when non-empty.
func Name(s string) error {
	if utf8.RuneCountInString(s) > MaxName {
		return ErrNameTooLong
	}
	return nil
}

// Phone checks length when non-empty.
func Phone(s string) error {
	if utf8.RuneCountInString(s) > MaxPhone {
		return ErrPhoneTooLong
	}
	return nil
}

// City checks length when non-empty.
func City(s string) error {
	if utf8.RuneCountInString(s) > MaxCity {
		return ErrCityTooLong
	}
	return nil
}

// NormalizeState uppercases and trims. Empty stays empty.
func NormalizeState(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

// State allows empty (optional). When set, must be a valid 2-letter US code (incl. DC).
func State(s string) error {
	code := NormalizeState(s)
	if code == "" {
		return nil
	}
	if !IsUSState(code) {
		return ErrInvalidState
	}
	return nil
}

// RequireState requires a non-empty valid US state code.
func RequireState(s string) error {
	code := NormalizeState(s)
	if code == "" {
		return ErrInvalidState
	}
	if !IsUSState(code) {
		return ErrInvalidState
	}
	return nil
}
