package service

import (
	"strings"
	"errors"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func CompareSymbol(r rune) bool {
	return strings.ContainsRune("АБВГДЕЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЬЫЭЮЯ1234567890,:?'/()“”=+@", r)
}



func ConvertText(text string) (string, error) {
	if text == "" {
		return "", errors.New("Empty string")
	}
	var result string
	if strings.ContainsFunc(strings.ToUpper(text), CompareSymbol) {
		result = morse.ToMorse(text)
	} else {
		result = morse.ToText(text)
	}
	return result, nil
}
