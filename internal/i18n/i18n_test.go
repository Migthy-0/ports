package i18n

import (
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in      string
		want    Lang
		wantErr bool
	}{
		{"en", EN, false},
		{"EN", EN, false},
		{"English", EN, false},
		{"es", ES, false},
		{"ES", ES, false},
		{"Spanish", ES, false},
		{"español", ES, false},
		{"Español", ES, false},
		{"es_MX.UTF-8", ES, false},
		{"en_US", EN, false},
		{"en_US.UTF-8", EN, false},
		{"es-AR", ES, false},
		{"  es ", ES, false},
		{"", "", true},
		{"xx", "", true},
		{"fr_FR", "", true},
	}
	for _, c := range cases {
		got, err := Parse(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("Parse(%q) err = %v, wantErr %v", c.in, err, c.wantErr)
			continue
		}
		if got != c.want {
			t.Errorf("Parse(%q) = %q, want %q", c.in, got, c.want)
		}
		if err != nil && !strings.Contains(err.Error(), "en, es") {
			t.Errorf("error %q does not list the supported values", err)
		}
	}
}

// withCatalogs swaps the catalogs for the duration of a test.
func withCatalogs(t *testing.T, en, es map[string]string) {
	t.Helper()
	oldEN, oldES, oldLang := catalogEN, catalogES, Current()
	catalogEN, catalogES = en, es
	t.Cleanup(func() { catalogEN, catalogES = oldEN, oldES; Set(oldLang) })
}

func TestDefaultIsEnglish(t *testing.T) {
	if Current() != EN {
		t.Errorf("default = %q, want en", Current())
	}
}

func TestSetCurrent(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	Set(ES)
	if Current() != ES {
		t.Errorf("Current() = %q, want es", Current())
	}
	Set(EN)
	if Current() != EN {
		t.Errorf("Current() = %q, want en", Current())
	}
}

func TestFallbackOrder(t *testing.T) {
	withCatalogs(t,
		map[string]string{"both": "english", "only.en": "only english"},
		map[string]string{"both": "español", "only.es": "solo español"})
	Set(ES)
	if got := T("both"); got != "español" {
		t.Errorf("both = %q", got)
	}
	if got := T("only.en"); got != "only english" {
		t.Errorf("fallback to EN = %q", got)
	}
	if got := T("absent.id"); got != "absent.id" {
		t.Errorf("fallback to id = %q", got)
	}
	Set(EN)
	if got := T("only.es"); got != "only.es" {
		t.Errorf("EN must not read ES: %q", got)
	}
	Set(Lang("zz"))
	if got := T("both"); got != "english" {
		t.Errorf("unknown lang = %q", got)
	}
}

func TestTArgs(t *testing.T) {
	withCatalogs(t,
		map[string]string{"n": "port %d is %s", "plain": "100% sure"},
		map[string]string{"n": "puerto %d está %s", "plain": "100% seguro"})
	Set(ES)
	if got := T("n", 80, "libre"); got != "puerto 80 está libre" {
		t.Errorf("got %q", got)
	}
	Set(EN)
	if got := T("n", 80, "free"); got != "port 80 is free" {
		t.Errorf("got %q", got)
	}
	if got := T("plain"); got != "100% sure" {
		t.Errorf("no args must not format: %q", got)
	}
	if got := T("absent %d", 3); got != "absent 3" {
		t.Errorf("id fallback with args = %q", got)
	}
}

func TestConcurrentSetAndT(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if i%2 == 0 {
					Set(ES)
				} else {
					Set(EN)
				}
				_ = T("launch.err.port_invalid", 1)
				_ = Current()
			}
		}(i)
	}
	wg.Wait()
}

var verbRE = regexp.MustCompile(`%[a-z]`)

func TestCatalogsInSync(t *testing.T) {
	if len(catalogEN) == 0 || len(catalogES) == 0 {
		t.Fatal("empty catalog")
	}
	for k, en := range catalogEN {
		es, ok := catalogES[k]
		if !ok {
			t.Errorf("key %q missing in ES", k)
			continue
		}
		if en == "" || es == "" {
			t.Errorf("key %q has an empty value", k)
		}
		ve, vs := verbRE.FindAllString(en, -1), verbRE.FindAllString(es, -1)
		if strings.Join(ve, " ") != strings.Join(vs, " ") {
			t.Errorf("key %q: verbs differ: en %v es %v", k, ve, vs)
		}
	}
	for k := range catalogES {
		if _, ok := catalogEN[k]; !ok {
			t.Errorf("key %q missing in EN", k)
		}
	}
}
