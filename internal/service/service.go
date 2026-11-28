package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

const morseChars = ".- /\n\r\t"

func AutoConvert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("пустая строка")
	}

	if strings.Trim(trimmed, morseChars) == "" {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}
