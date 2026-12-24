package exercise

import (
	"errors"
	"strings"
)

var ErrInvalidLanguageCode = errors.New("invalid language code")

type LanguageCode int

const (
	US_EN LanguageCode = iota + 1
	BR_PT LanguageCode = iota + 1
)

func NewLanguageCode(languageCode string) (LanguageCode, error) {
	languageCode = strings.TrimSpace(strings.ToLower(languageCode))

	switch languageCode {
	case "us_en":
		return US_EN, nil
	case "br_pt":
		return BR_PT, nil
	default:
		return 0, ErrInvalidLanguageCode
	}
}

func (lc LanguageCode) ToString() string {
	switch lc {
	case US_EN:
		return "us_en"
	case BR_PT:
		return "br_pt"
	default:
		return ""
	}
}
