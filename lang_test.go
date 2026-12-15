package main

import (
	"reflect"
	"testing"

	"openports/internal/i18n"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestResolveLanguage(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		env      map[string]string
		want     i18n.Lang
		wantRest []string
		wantErr  bool
	}{
		{"default", nil, nil, i18n.EN, nil, false},
		{"env", nil, map[string]string{"PUERTOS_LANG": "es"}, i18n.ES, nil, false},
		{"flag beats env", []string{"--lang", "en"}, map[string]string{"PUERTOS_LANG": "es"}, i18n.EN, nil, false},
		{"flag es beats env en", []string{"--lang", "es"}, map[string]string{"PUERTOS_LANG": "en"}, i18n.ES, nil, false},
		{"equals form", []string{"--lang=es"}, nil, i18n.ES, nil, false},
		{"keeps other args", []string{"--lang", "es", "--version"}, nil, i18n.ES, []string{"--version"}, false},
		{"other args before", []string{"-v", "--lang=es"}, nil, i18n.ES, []string{"-v"}, false},
		{"bad flag", []string{"--lang", "xx"}, nil, "", nil, true},
		{"bad env", nil, map[string]string{"PUERTOS_LANG": "xx"}, "", nil, true},
		{"bad flag even with good env", []string{"--lang=xx"}, map[string]string{"PUERTOS_LANG": "es"}, "", nil, true},
		{"good flag ignores bad env", []string{"--lang=es"}, map[string]string{"PUERTOS_LANG": "xx"}, i18n.ES, nil, false},
		{"missing value", []string{"--lang"}, nil, "", nil, true},
		{"empty equals", []string{"--lang="}, nil, "", nil, true},
	}
	for _, c := range cases {
		got, rest, err := resolveLanguage(c.args, envOf(c.env))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
			continue
		}
		if err != nil {
			continue
		}
		if got != c.want {
			t.Errorf("%s: lang = %q, want %q", c.name, got, c.want)
		}
		if len(rest) != len(c.wantRest) || (len(rest) > 0 && !reflect.DeepEqual(rest, c.wantRest)) {
			t.Errorf("%s: rest = %v, want %v", c.name, rest, c.wantRest)
		}
	}
}
