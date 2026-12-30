// SPDX-License-Identifier: LGPL-3.0-or-later

// Package i18n is the string catalog for this module's user-facing
// vocabulary and grammar. It is the single source of truth for localized
// calendar and time wording — month, weekday, zodiac, era, calendar-system,
// holiday and moon-phase names, the Chinese-year phrase, and relative-day
// phrasing — so a consumer renders what calendar/names.go produces rather
// than re-deriving this vocabulary itself.
//
// The model is deliberately small: flat dot-notation keys, one JSON file
// per locale, English as the canonical source and runtime fallback,
// "{name}"-style interpolation. Adding a language is adding its JSON file
// under locales/ and one entry in the registration list below; a catalog
// missing some keys still works, since T falls back to English (and finally
// to the bare key) for anything absent. The effective locale is configured
// by the consuming application; this package does no sniffing of its own.
//
// # Layering
//
// The vocabulary above belongs to this module, but a renderer has wording
// of its own — a command line's error messages, a page's captions — that
// this catalog has no business carrying. Such a consumer builds its own
// Catalog with New, naming Builtin() as the layer beneath it, and reads
// everything through that one value: its own keys resolve from its own
// files, calendar vocabulary from ours. Nothing is registered anywhere, so
// two consumers in one process cannot collide, and which layer a key came
// from is decided by where it was found rather than by who loaded last.
//
// A lookup walks the layers in the requested language first and only then
// repeats the walk in English: a Russian phrase from a lower layer is a
// better answer than an English one from the top.
//
// The layering runs one way, and it is worth being exact about which. A
// consumer's layer answers for the consumer's own keys and can supply a
// form this catalog does not carry; it does not override the calendar
// vocabulary, because calendar/names reads Builtin() directly and never
// sees the consumer's value. That is the intended arrangement -- the
// vocabulary is this module's to define -- and it is stated here because
// the alternative reading, that a consumer can replace a month name by
// shadowing its key, is one the word "layer" invites.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

// Locale is a two-letter language code.
type Locale string

const (
	EN Locale = "en"
	RU Locale = "ru"
	UK Locale = "uk"
	BE Locale = "be"
	IT Locale = "it"
	DE Locale = "de"
	FR Locale = "fr"

	// Default is the fallback locale: used when a request resolves to no
	// supported locale, and the source T falls back to for keys missing
	// from another catalog.
	Default = EN
)

// registered lists every shipped locale, in registration order; it is both
// the load list and the supported-set.
var registered = []Locale{EN, RU, UK, BE, IT, DE, FR}

//go:embed locales/*.json
var localesFS embed.FS

type catalog map[string]string

// Catalog is one layer of message tables, optionally stacked on the layer
// it falls back to. It is a value, not a registry: a consumer holds its own
// and passes it where wording is rendered.
type Catalog struct {
	tables map[Locale]catalog
	base   *Catalog
}

// builtin is this module's own catalog — the calendar and time vocabulary
// described above. It is the layer a consumer's catalog stands on.
var builtin *Catalog

// Builtin returns this module's own catalog: the calendar and time
// vocabulary described above, and the layer a consumer's own catalog stands
// on.
//
// It is a function and not a variable because a variable is a shared mutable
// table, which is the exact thing this package's documentation promises not
// to have. Any code in the process could have replaced or zeroed it, and
// every consumer would have been reading from whatever it was replaced with.
func Builtin() *Catalog { return builtin }

func init() {
	c, err := load(localesFS, "locales", nil)
	if err != nil {
		panic("i18n: " + err.Error())
	}
	for _, l := range registered {
		if _, ok := c.tables[l]; !ok {
			panic("i18n: no catalog for registered locale " + string(l))
		}
	}
	builtin = c
}

// New reads one JSON file per locale — "ru.json" and so on — from dir
// within fsys, and returns a Catalog that falls back to base for anything
// it does not define. base may be nil for a standalone layer; a consumer of
// this module normally passes Builtin().
//
// Only registered locales may be shipped: a file named for a language this
// module does not support could never be reached, since Resolve turns an
// unrecognized code into Default, so it is reported as an error rather than
// loaded and silently ignored. A layer need not cover every locale, nor
// every key — that is what the layer beneath it and the English fallback
// are for.
func New(fsys fs.FS, dir string, base *Catalog) (*Catalog, error) {
	return load(fsys, dir, base)
}

func load(fsys fs.FS, dir string, base *Catalog) (*Catalog, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, err
	}
	c := &Catalog{tables: make(map[Locale]catalog, len(entries)), base: base}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || path.Ext(name) != ".json" {
			continue
		}
		loc := Locale(strings.TrimSuffix(name, ".json"))
		if !isRegistered(loc) {
			return nil, &localeError{Dir: dir, File: name, Locale: loc}
		}
		data, err := fs.ReadFile(fsys, path.Join(dir, name))
		if err != nil {
			return nil, err
		}
		var t catalog
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, err
		}
		c.tables[loc] = t
	}
	return c, nil
}

// localeError reports a catalog file named for a language this module does
// not support, and so one no lookup could ever reach.
//
// It is unexported: nobody inspects it with errors.As, and there is nothing
// to do with it if they did. A catalog that names an unknown language is a
// mistake in the build, not a condition to recover from at run time.
type localeError struct {
	Dir    string
	File   string
	Locale Locale
}

func (e *localeError) Error() string {
	return "i18n: " + path.Join(e.Dir, e.File) + ": " + string(e.Locale) + " is not a registered locale"
}

func isRegistered(loc Locale) bool {
	for _, l := range registered {
		if l == loc {
			return true
		}
	}
	return false
}

// Locales returns every registered locale, in registration order (English
// first, as the canonical source). A consumer that has to enumerate the
// languages it supports -- to list them, or to check it has interface text
// for each -- reads this rather than keeping its own copy that can drift
// out of step with the catalogs.
func Locales() []Locale {
	out := make([]Locale, len(registered))
	copy(out, registered)
	return out
}

// IsSupported reports whether code names a registered locale.
func IsSupported(code string) bool {
	return isRegistered(Locale(code))
}

// Resolve maps an arbitrary configured language code to a supported Locale,
// falling back to Default for anything unrecognized — so a stored
// preference can never produce an unrenderable locale.
func Resolve(code string) Locale {
	if IsSupported(code) {
		return Locale(code)
	}
	return Default
}

// Lookup returns the raw translation for key in exactly loc, searching this
// layer and then the ones beneath it, and reporting whether it was present.
// Unlike T it does not fall back to English or to the key itself: a caller
// resolving a grammatical case wants to know a form is truly absent from
// this language (so it can degrade to that same language's base form)
// rather than silently borrow English's.
func (c *Catalog) Lookup(loc Locale, key string) (string, bool) {
	for l := c; l != nil; l = l.base {
		if t, ok := l.tables[loc]; ok {
			if s, ok := t[key]; ok {
				return s, true
			}
		}
	}
	return "", false
}

// T looks up key in loc, falling back to English and then to the key itself
// (a missing translation degrades to a visible but harmless placeholder,
// not a crash). Each language is searched through every layer before the
// next language is tried. kv are alternating name/value pairs interpolated
// into "{name}" placeholders, e.g. T(RU, "home.dayOfYear", "n", 174).
func (c *Catalog) T(loc Locale, key string, kv ...any) string {
	if s, ok := c.Lookup(loc, key); ok {
		return interpolate(s, kv)
	}
	if s, ok := c.Lookup(Default, key); ok {
		return interpolate(s, kv)
	}
	return key
}

func interpolate(s string, kv []any) string {
	for i := 0; i+1 < len(kv); i += 2 {
		name, ok := kv[i].(string)
		if !ok {
			continue
		}
		s = strings.ReplaceAll(s, "{"+name+"}", toString(kv[i+1]))
	}
	return s
}

// toString renders an interpolated value. Every integer kind is listed
// because a caller reaches for whichever one its data already has -- a
// day-of-month is a uint8, a day count an int64 -- and a placeholder that
// silently rendered as nothing for the kinds nobody had thought of yet was
// worse than one that renders something odd: an empty sentence reads as a
// missing translation, which sends the reader to the wrong file.
//
// Floats are formatted to the shortest form that round-trips, so 12.5 stays
// "12.5" and 12.0 becomes "12". A caller that wants a fixed number of
// decimals has already decided something this package cannot know, and
// formats the value itself before passing it as a string.
func toString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case int:
		return strconv.Itoa(x)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(x)
	}
}
