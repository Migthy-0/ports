// Package i18n is a tiny translation layer: a catalog per language, a
// process-wide current language and a T function that never fails.
package i18n

import (
	"fmt"
	"strings"
	"sync/atomic"
)

// Lang is a supported display language.
type Lang string

const (
	EN Lang = "en"
	ES Lang = "es"
)

var current atomic.Value // holds a Lang

func init() { current.Store(EN) }

// Parse turns a user-supplied value (flag, environment variable, locale such
// as es_MX.UTF-8) into a Lang.
func Parse(s string) (Lang, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "english":
		return EN, nil
	case "spanish", "español":
		return ES, nil
	}
	if i := strings.IndexAny(v, "_-."); i >= 0 {
		v = v[:i]
	}
	switch v {
	case "en":
		return EN, nil
	case "es":
		return ES, nil
	}
	return "", fmt.Errorf("unknown language %q (supported: en, es)", s)
}

// Set changes the current language. Safe for concurrent use.
func Set(l Lang) { current.Store(l) }

// Current returns the current language. Safe for concurrent use.
func Current() Lang { return current.Load().(Lang) }

func catalogFor(l Lang) map[string]string {
	if l == ES {
		return catalogES
	}
	return catalogEN
}

// T returns the text for key in the current language, falling back to English
// and then to the key itself. With args it formats the text with fmt.Sprintf.
func T(key string, args ...any) string {
	text, ok := catalogFor(Current())[key]
	if !ok {
		text, ok = catalogEN[key]
	}
	if !ok {
		text = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(text, args...)
	}
	return text
}
