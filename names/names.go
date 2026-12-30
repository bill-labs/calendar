// SPDX-License-Identifier: LGPL-3.0-or-later

package names

// Package names is the module's naming layer: it turns the numeric indices
// and catalog keys the computation packages emit into display strings in a
// language — weekday, month, era and calendar-system names, zodiac names,
// the Chinese-year phrase (composed from the catalog's own inflections, see
// below), moon-phase and holiday names, and the relative-day phrase.
//
// It is the only package in this module that imports i18n, and therefore the
// only one that puts the embedded locale catalogs into a binary. Everything
// below it — calendar, almanac, astro — returns indices, day counts and
// catalog keys and never a sentence, so a consumer with its own vocabulary
// takes those and never links this package at all.
//
// Machine-facing formatting is a different job and lives elsewhere:
// calendar/civil writes C-locale timestamps for other software to parse.

import (
	"strconv"
	"strings"

	"go.one-one.info/calendar"
	"go.one-one.info/calendar/i18n"
)

// Weekday returns the localized full name of weekday wd
// (0=Monday..6=Sunday).
func Weekday(wd calendar.Weekday, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "weekday."+strconv.Itoa(int(wd)))
}

// WeekdayCase returns weekday wd inflected into grammatical case gc,
// looking up "weekday.<case>.<wd>" and falling back to the same locale's
// nominative when that locale does not inflect (see MonthCase, which
// applies the identical rule to months).
func WeekdayCase(wd calendar.Weekday, gc Case, lang i18n.Locale) string {
	if slug := gc.slug(); slug != "" {
		if s, ok := i18n.Builtin().Lookup(lang, "weekday."+slug+"."+strconv.Itoa(int(wd))); ok {
			return s
		}
	}
	return Weekday(wd, lang)
}

// WeekdayShort returns the localized abbreviation of weekday wd
// (0=Monday..6=Sunday).
func WeekdayShort(wd calendar.Weekday, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "weekday.short."+strconv.Itoa(int(wd)))
}

// Case names the grammatical case a noun is rendered in. The home
// page needs two: the dictionary Nominative a month takes standing alone (a
// heading, a picker — "Июнь") and the Genitive many inflected languages use
// for the month inside a running "day month year" date ("1 июня", not
// "1 июнь"). Uninflected languages (English) use one form for both. Adding a
// case is additive: a language declares only the cases it actually inflects.
type Case uint8

const (
	Nominative Case = iota
	Genitive
)

// slug is the case's catalog-key segment (empty for the nominative, which is
// stored under the bare "month.<m>" key).
func (c Case) slug() string {
	if c == Genitive {
		return "gen"
	}
	return ""
}

// Month returns the localized nominative name of month m
// (1=January..12=December).
func Month(m uint8, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "month."+strconv.Itoa(int(m)))
}

// MonthCase returns month m (1..12) inflected into grammatical case gc.
// It looks up the case-qualified catalog key "month.<case>.<m>" in the active
// locale and, when that locale does not define it — an uninflected language,
// or a case simply not supplied — falls back to the same locale's nominative
// "month.<m>" (never to English's inflection). So English needs no case keys
// and a new inflected language adds only the forms it truly changes.
func MonthCase(m uint8, gc Case, lang i18n.Locale) string {
	if slug := gc.slug(); slug != "" {
		if s, ok := i18n.Builtin().Lookup(lang, "month."+slug+"."+strconv.Itoa(int(m))); ok {
			return s
		}
	}
	return Month(m, lang)
}

// ZodiacSign returns the localized Western zodiac sign name for sign
// (0..11, see Description.ZodiacSign).
func ZodiacSign(sign int, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "zodiac."+strconv.Itoa(sign))
}

// MoonPhase returns the localized name for a moon-phase key (see the
// astro package's Phase.Key()).
func MoonPhase(key string, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "moon."+key)
}

// Holiday returns the localized name for a holiday key (see
// HolidayID.Key()).
func Holiday(key string, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "holiday."+key)
}

// HolidayRite returns the localized name for a holiday key, qualified by
// which tradition keeps it -- "Pascha (Orthodox)" -- when rite names one
// (see HolidayID.Rite()) and bare when it does not.
//
// The caller decides, because only the caller knows what else is on the
// calendar: the qualifier is information when both traditions are shown
// together and noise in every other case, which is why it is not baked
// into the name. A holiday the other tradition does not keep has no rite
// and is never qualified, whatever the caller passes.
func HolidayRite(key, rite string, lang i18n.Locale) string {
	name := Holiday(key, lang)
	if rite == "" {
		return name
	}
	word, ok := i18n.Builtin().Lookup(lang, "holiday.rite."+rite)
	if !ok {
		return name
	}
	return i18n.Builtin().T(lang, "holiday.rite.qualified", "name", name, "rite", word)
}

// CalendarSystemBare returns sys's localized name on its own, with no
// "calendar" noun after it — "Julian" / "Юлианский" — for use as a label
// where the noun would be redundant. CalendarSystem is the full phrase.
func CalendarSystemBare(sys calendar.System, lang i18n.Locale) string {
	return i18n.Builtin().T(lang, "calendarSystem."+strconv.Itoa(int(sys)))
}

// CalendarSystem returns sys's localized name together with the
// localized word for "calendar", e.g. "Gregorian calendar" / "Григорианский
// календарь" / "calendario gregoriano". Adjective-then-noun is not
// universal and neither is the capitalization the two orders want, so a
// catalog may carry the whole phrase per system under
// "calendarSystem.full.<sys>"; a catalog that does not gets the two words
// joined in that order.
func CalendarSystem(sys calendar.System, lang i18n.Locale) string {
	if s, ok := i18n.Builtin().Lookup(lang, "calendarSystem.full."+strconv.Itoa(int(sys))); ok {
		return s
	}
	return CalendarSystemBare(sys, lang) + " " + i18n.Builtin().T(lang, "calendarSystem.calendarWord")
}

// EraSuffix returns the era suffix appended to a year: "" for AD, the
// localized BC suffix (" BC" / " до н.э.") for BC.
func EraSuffix(era calendar.Era, lang i18n.Locale) string {
	if era == calendar.BeforeChrist {
		return i18n.Builtin().T(lang, "era.bcSuffix")
	}
	return ""
}

// MonthYear renders a date's month and year, e.g. "June 2026" /
// "Июнь 2026" (the month stands alone, so it stays nominative in Russian).
func MonthYear(d calendar.Date, lang i18n.Locale) string {
	return Month(d.Month(), lang) + " " + strconv.FormatInt(d.Year(), 10) + EraSuffix(d.Era(), lang)
}

// FormatYMD renders a full date, e.g. "23 June 2026" / "23 июня 2026" /
// "23. Juni 2026" / "31 December 1 BC". Day, month and year run together as one phrase, so the
// month takes the genitive case languages use inside a date ("23 июня", not
// "23 Июнь"); English is uninflected and reads the same. A month standing
// alone stays nominative — that is MonthYear, not this.
func FormatYMD(d calendar.Date, lang i18n.Locale) string {
	return FormatDayMonth(int(d.Day()), d.Month(), lang) + " " +
		strconv.FormatInt(d.Year(), 10) + EraSuffix(d.Era(), lang)
}

// FormatDayMonth renders a day and month without the year, e.g. "1 July" /
// "1 июля" — for compact rows (a weekly weather forecast) where the year is
// obvious from context. The month takes the genitive, as in a full date.
func FormatDayMonth(day int, month uint8, lang i18n.Locale) string {
	return DayOfMonth(day, lang) + " " + MonthCase(month, Genitive, lang)
}

// DayOfMonth renders the day's number as it stands before the month in a
// date: "23" in most languages, "23." in German, and "1er" for the first in
// French. A catalog writes a day that is spelt its own way under
// "date.day.<n>" and the pattern for the rest under "date.day", with the
// number as {day}.
func DayOfMonth(day int, lang i18n.Locale) string {
	if s, ok := i18n.Builtin().Lookup(lang, "date.day."+strconv.Itoa(day)); ok {
		return s
	}
	return i18n.Builtin().T(lang, "date.day", "day", day)
}

// The Chinese-year name is composed rather than stored whole, because the
// element and the animal are separate words and a language may bend either
// one. Three things vary, and all three live in the catalogs:
//
//   - grammatical case: the name stands alone under a "Chinese year" label
//     in the nominative, but follows "год …" in the genitive;
//   - the animal's grammatical gender, which the element agrees with where
//     the element is an adjective ("огненная лошадь", "огненный бык");
//   - word order, which is not universal — Italian says "Cavallo di Fuoco",
//     the animal first, joined by a preposition.
//
// The keys are "chinese.element.<quals>.<0..4>" and
// "chinese.animal.<quals>.<0..11>", with the qualifiers "gen" and "fem" in
// that order, plus "chinese.animal.gender.<n>" ("m"/"f") and the
// "chinese.yearName" template. Every qualifier is optional: a language that
// inflects nothing supplies none of them and each lookup falls back to the
// bare key it does supply, which is why English needs no entry beyond the
// twelve animals and five elements.
//
// One consequence worth stating: "chinese.element.<n>" is the form the
// element takes *inside the year name*, not a dictionary entry for the
// element itself. In English and Italian that is the noun ("Fire",
// "Fuoco"); in the Slavic languages it is the adjective the animal takes
// ("Огненный", not "Огонь").

// chineseForm looks a year-name word up under the most specific catalog key
// the language actually supplies, dropping qualifiers until something
// matches: "chinese.element.gen.fem.3", then ".gen.3", then ".fem.3", then
// the bare "chinese.element.3". Lookup rather than T for every qualified
// key, so a language never borrows another language's inflection — only the
// final bare key falls back to English.
func chineseForm(lang i18n.Locale, kind string, idx int, quals ...string) string {
	base := "chinese." + kind + "."
	n := strconv.Itoa(idx)
	for mask := 1<<len(quals) - 1; mask > 0; mask-- {
		key := base
		for i, q := range quals {
			if mask&(1<<(len(quals)-1-i)) != 0 {
				key += q + "."
			}
		}
		if s, ok := i18n.Builtin().Lookup(lang, key+n); ok {
			return s
		}
	}
	return i18n.Builtin().T(lang, base+n)
}

// chineseAnimalIsFeminine reports whether branch's animal noun is feminine
// in lang, which decides the element's ending and, in Italian, the article
// in ChineseYearPhrase. A language that does not mark gender says nothing
// and every animal is treated as masculine — the unmarked case.
func chineseAnimalIsFeminine(branch int, lang i18n.Locale) bool {
	g, _ := i18n.Builtin().Lookup(lang, "chinese.animal.gender."+strconv.Itoa(branch))
	return g == "f"
}

// chineseYearWords composes the element and the animal into the year name in
// grammatical case gc, using the language's own word order.
func chineseYearWords(stem, branch int, lang i18n.Locale, gc Case) string {
	var animalQuals, elementQuals []string
	if slug := gc.slug(); slug != "" {
		animalQuals = append(animalQuals, slug)
		elementQuals = append(elementQuals, slug)
	}
	if chineseAnimalIsFeminine(branch, lang) {
		elementQuals = append(elementQuals, "fem")
	}

	tmpl, ok := i18n.Builtin().Lookup(lang, "chinese.yearName")
	if !ok {
		tmpl = "{element} {animal}"
	}
	return strings.NewReplacer(
		"{element}", chineseForm(lang, "element", stem, elementQuals...),
		"{animal}", chineseForm(lang, "animal", branch, animalQuals...),
	).Replace(tmpl)
}

// ChineseYear renders the year's element/animal name on its own, in the
// nominative — "Fire Horse" / "Огненная лошадь" / "Cavallo di Fuoco" — for
// display under a "Chinese year" label, where ChineseYearPhrase's "year of
// the …" would be redundant. stem is 0..4 (Description.ChineseStem), branch
// 0..11 (Description.ChineseBranch).
func ChineseYear(stem, branch int, lang i18n.Locale) string {
	return chineseYearWords(stem, branch, lang, Nominative)
}

// ChineseYearPhrase renders the Christian-calendar adaptation of the Chinese
// zodiac year as a full localized phrase — "year of the Fire Horse" / "год
// огненной лошади" / "anno del Cavallo di Fuoco" — making clear it is a year
// *named after* the element/animal, not the Chinese calendar itself. The
// name goes in the genitive where the language has one; where the frame
// itself agrees with the animal's gender (Italian's del/della), the catalog
// supplies a "chinese.yearPhrase.fem" beside the plain key.
func ChineseYearPhrase(stem, branch int, lang i18n.Locale) string {
	key := "chinese.yearPhrase"
	if chineseAnimalIsFeminine(branch, lang) {
		if _, ok := i18n.Builtin().Lookup(lang, key+".fem"); ok {
			key += ".fem"
		}
	}
	return i18n.Builtin().T(lang, key, "name", chineseYearWords(stem, branch, lang, Genitive))
}

// RelativePhrase describes a day relative to today by its signed day delta:
// "Today" / "Tomorrow" / "Yesterday" / "in N days" / "N days ago" (Russian:
// "Сегодня" / "Завтра" / "Вчера" / "через N дн." / "N дн. назад").
func RelativePhrase(totalDays int64, lang i18n.Locale) string {
	switch {
	case totalDays == 0:
		return i18n.Builtin().T(lang, "relative.today")
	case totalDays == 1:
		return i18n.Builtin().T(lang, "relative.tomorrow")
	case totalDays == -1:
		return i18n.Builtin().T(lang, "relative.yesterday")
	case totalDays > 0:
		return i18n.Builtin().T(lang, "relative.in", "d", totalDays)
	default:
		return i18n.Builtin().T(lang, "relative.ago", "d", -totalDays)
	}
}
