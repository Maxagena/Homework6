package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) bool {
	allowed := ".- "
	for _, r := range s {
		if !strings.ContainsRune(allowed, r) {
			return false
		}
	}
	return true
}
func Translate(s string) (string, error) {
	var strResult string
	if isMorse(s) {
		strResult = morse.ToText(s)
	} else {
		strResult = morse.ToMorse(s)
	}

	return strResult, nil
}
