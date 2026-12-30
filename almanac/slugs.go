// SPDX-License-Identifier: LGPL-3.0-or-later

package almanac

// The CSS icon slugs. They sit in the computation layer rather than beside
// the names they accompany, because a slug is not a name: it is a stable
// identifier a stylesheet keys on, and it must not change when the language
// does. A consumer that drops the naming layer entirely still needs these to
// pick an icon.

// zodiacSignSlugs are CSS-safe English slugs for sign (0..11, the same
// order as the "zodiac.0".."zodiac.11" catalog keys), for icon classes that
// must stay stable independent of the active locale.
var zodiacSignSlugs = [12]string{
	"capricorn", "aquarius", "pisces", "aries", "taurus", "gemini",
	"cancer", "leo", "virgo", "libra", "scorpio", "sagittarius",
}

// ZodiacSlug returns sign's locale-independent CSS slug (see
// zodiacSignSlugs), for use as an icon class suffix alongside the localized
// text names.ZodiacSign returns for the same sign.
func ZodiacSlug(sign int) string { return zodiacSignSlugs[sign] }

// chineseAnimalSlugs are CSS-safe English slugs for branch (0..11, the same
// order as the "chinese.animal.0".."chinese.animal.11" catalog keys), for
// icon classes that must stay stable independent of the active locale.
var chineseAnimalSlugs = [12]string{
	"monkey", "rooster", "dog", "pig", "rat", "ox",
	"tiger", "rabbit", "dragon", "snake", "horse", "goat",
}

// ChineseAnimalSlug returns branch's locale-independent CSS slug (see
// chineseAnimalSlugs), for use as an icon class suffix alongside
// names.ChineseYearPhrase's localized text. There is no equivalent for the
// stem/element (see Description.ChineseStem) — only the animal gets an icon,
// the element stays text-only in the phrase.
func ChineseAnimalSlug(branch int) string { return chineseAnimalSlugs[branch] }
