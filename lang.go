package main

import (
	"errors"
	"strings"

	"openports/internal/i18n"
)

const (
	langEnv = "PORTS_LANG"
	// legacyLangEnv is the name shipped up to v0.4.0; it stays as a fallback.
	legacyLangEnv = "PUERTOS_LANG"
)

// resolveLanguage picks the display language: the --lang flag (either
// "--lang <v>" or "--lang=<v>"), then the PORTS_LANG variable, then the legacy
// PUERTOS_LANG variable, then English.
// It returns the arguments left after removing the flag. The environment is
// only read when the flag is absent, so a bad variable cannot override a good
// flag.
func resolveLanguage(args []string, env func(string) string) (i18n.Lang, []string, error) {
	rest := make([]string, 0, len(args))
	value, found := "", false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--lang":
			if i+1 >= len(args) {
				return "", nil, errors.New("--lang needs a value (supported: en, es)")
			}
			i++
			value, found = args[i], true
		case strings.HasPrefix(a, "--lang="):
			value, found = strings.TrimPrefix(a, "--lang="), true
		default:
			rest = append(rest, a)
		}
	}
	if !found {
		value = env(langEnv)
		if strings.TrimSpace(value) == "" {
			value = env(legacyLangEnv)
		}
		if strings.TrimSpace(value) == "" {
			return i18n.EN, rest, nil
		}
	}
	lang, err := i18n.Parse(value)
	if err != nil {
		return "", nil, err
	}
	return lang, rest, nil
}
