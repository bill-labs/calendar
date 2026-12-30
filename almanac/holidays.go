// SPDX-License-Identifier: LGPL-3.0-or-later

// Package almanac provides the calendar-description logic: holiday
// lookup, Orthodox and Western Easter, month grids, and full per-date
// descriptions (week number, day of year, equivalent dates in other
// calendar systems, Chinese zodiac, Western zodiac sign).
//
// Nothing here renders display text. Every result is locale-independent
// data — indices, stable catalog keys, and CSS slugs — and turning
// those into words is the separate calendar/names package, which is
// where i18n gets reached for. That split used to be file-by-file inside
// one package; it is a package boundary now, so a caller with its own
// vocabulary can depend on this package alone and never pull the
// built-in catalog in at all.
package almanac

import (
	"go.one-one.info/calendar"
)

// HolidayID identifies one named holiday or observance, ported from the
// constants at the top of Refs/Calendar/Holidays.hs.
type HolidayID int

const (
	EasterDay HolidayID = iota
	PalmSunday
	AscensionOfChrist
	Pentecost
	TheophanyOfChrist
	PresentationOfJesus
	Annunciation
	TransfigurationOfJesus
	DormitionOfMary
	NativityOfMary
	ExaltationOfTheCross
	PresentationOfMary
	NativityOfChrist
	OldNewYear
	NativityOfJohn
	FeastOfPeterAndPaul
	BeheadingOfJohn
	IntercessionOfTheotokos
	ForgivenessSunday

	// Holy Week and the start of Great Lent. None of these is a feast --
	// the East ranks them above every feast precisely because they are
	// not one -- and the fixed entries below them are the great feasts
	// outside the Twelve that the original table simply lacked. The
	// Circumcision is the fifth of those four-plus-one, named in
	// holidayTable's own comment as the one left out.
	GreatThursday
	GreatFriday
	GreatSaturday
	CleanMonday
	CircumcisionOfChrist
	NativityEve
	TheophanyEve
	StNicholas
	StGeorge

	// Western (Catholic/Gregorian) tradition. Movable feasts are
	// computed from WesternEaster, not AlexandrianEaster -- a distinct
	// Gregorian-calendar computation, not just the Orthodox one
	// re-expressed in another system (see WesternEaster's doc comment).
	// Neither tradition is the default one: where a feast has an entry on
	// both sides the two are paired in holidayCounterparts, and Rite
	// hands the caller what it needs to mark them -- both or neither,
	// never one -- while both are on the same calendar. The names
	// themselves carry no qualifier.
	AshWednesday
	PalmSundayWestern
	HolyThursday
	GoodFriday
	EasterDayWestern
	EasterMonday
	AscensionOfChristWestern
	PentecostWestern
	CorpusChristi
	MaryMotherOfGod
	EpiphanyWestern
	CandlemasWestern
	AnnunciationWestern
	AssumptionOfMary
	AllSaintsDay
	ImmaculateConception
	ChristmasWestern
	HolySaturday
	ShroveTuesday
	PentecostMonday
	TrinitySunday
	AllSoulsDay
	StNicholasWestern
	ChristmasEveWestern
	StStephen

	NewYear
	NewYearsEve
	ProgrammersDay
	StValentinesDay
	Halloween
	SysadminsDay
	YouthDay
	FriendshipDay
	ToleranceDay
	ScienceDay
	WomensDay
	ChildrensDay
	EarthDay
	FoolsDay
	FamilyDay

	// Days the whole world keeps on one date. The test for membership is
	// not "somebody declared it": it is that the day falls on the same
	// date everywhere it is kept, and is recognised outside the country
	// that invented it. That is why Labour Day is here (1 May is a public
	// holiday in most of the world) and Mother's Day is not (six
	// different dates). A day that is one country's own belongs to
	// whoever fetches national observances per country, not to a table
	// compiled into every consumer of this module.
	LabourDay
	MotherLanguageDay
	HappinessDay
	Nowruz
	WaterDay
	HealthDay
	SpaceFlightDay
	BookDay
	PressFreedomDay
	EnvironmentDay
	OceansDay
	RefugeeDay
	YogaDay
	LiteracyDay
	PeaceDay
	OlderPersonsDay
	TeachersDay
	FoodDay
	UnitedNationsDay
	WorldChildrensDay
	EndViolenceAgainstWomenDay
	AidsDay
	HumanRightsDay

	// holidayIDCount is one past the last ID, so that a test walking every
	// holiday does not have to name whichever one happens to be last --
	// which it did, and which made adding a holiday at the end silently
	// shrink the walk.
	holidayIDCount
)

// Tradition selects which religious calendar tradition's holidays
// Describe/Grid include -- they are computed independently
// (see orthodoxHolidays/westernHolidays) and none is the "default":
// a caller that only wants one must say so explicitly.
//
// A tradition is really a pair -- which paschalion dates the movable
// feasts, and which calendar the fixed ones are written in -- and the
// two do not have to agree. The New Calendarist churches (Greek,
// Romanian, Bulgarian, and the Orthodox Church of Ukraine since
// September 2023) keep the Alexandrian paschalion but write the fixed
// feasts in the Revised Julian calendar, which is why
// TraditionOrthodoxRevised exists and is not merely TraditionOrthodox
// re-expressed: it moves Christmas to 25 December Gregorian while
// leaving Easter exactly where TraditionOrthodox puts it.
type Tradition string

const (
	TraditionNone     Tradition = "none"
	TraditionBoth     Tradition = "both"
	TraditionOrthodox Tradition = "orthodox"
	// TraditionOrthodoxRevised is the New Calendarist reckoning:
	// Alexandrian Easter, Revised Julian fixed feasts.
	TraditionOrthodoxRevised Tradition = "orthodox-revised"
	TraditionWestern         Tradition = "western"
)

// Valid reports whether t is one of the defined holiday traditions.
func (t Tradition) Valid() bool {
	switch t {
	case TraditionNone, TraditionBoth, TraditionOrthodox,
		TraditionOrthodoxRevised, TraditionWestern:
		return true
	default:
		return false
	}
}

// HolidayCategory groups holidays by display weight. Only the top two
// levels are colored -- Emphasis in grid.go has exactly GreatFeast and
// MajorHoliday above the plain weekday -- and MinorHoliday is the level
// that gets named without being marked.
//
// The three levels are Refs/Calendar/Strings.hs's, where each entry
// carried a sigil ('@', '$' or '!') that Style.hs turned into a color.
// What differs is how they are spent. The original gave '@' to all 36
// religious entries at once: every feast of both traditions was "great",
// which says the same thing as none of them being great. Here the
// religious entries are ranked by their own traditions' hierarchies (see
// holidayTable), so the top level means what its name says and the other
// two are not decoration.
type HolidayCategory int

const (
	GreatFeast HolidayCategory = iota
	MajorHoliday
	MinorHoliday
)

type holidayInfo struct {
	key      string
	category HolidayCategory
}

// holidayTable ranks each religious entry the way its own tradition
// ranks it, not by how widely the day is known:
//
//   - GreatFeast is the summit -- Pascha and the Twelve Great Feasts in
//     the East, the Paschal Triduum and the solemnities the year is built
//     on in the West.
//   - MajorHoliday is a real feast that is not one of those: the great
//     feasts outside the Twelve in the East, the remaining solemnities
//     and the privileged penitential days in the West.
//   - MinorHoliday is named, not celebrated: a day this calendar prints
//     that its tradition does not count as a feast at all, or ranks below
//     a solemnity.
//
// holidayInfo's key is the holiday's stable catalog key suffix, looked up
// as "holiday."+key in the active language; no display text lives here.
var holidayTable = [...]holidayInfo{
	// Pascha and the Twelve Great Feasts: the closed list every Orthodox
	// calendar prints under that heading, and the only Orthodox entries
	// that are "great" in the sense the word carries there.
	EasterDay:              {"easterDay", GreatFeast},
	PalmSunday:             {"palmSunday", GreatFeast},
	AscensionOfChrist:      {"ascensionOfChrist", GreatFeast},
	Pentecost:              {"pentecost", GreatFeast},
	TheophanyOfChrist:      {"theophanyOfChrist", GreatFeast},
	PresentationOfJesus:    {"presentationOfJesus", GreatFeast},
	Annunciation:           {"annunciation", GreatFeast},
	TransfigurationOfJesus: {"transfigurationOfJesus", GreatFeast},
	DormitionOfMary:        {"dormitionOfMary", GreatFeast},
	NativityOfMary:         {"nativityOfMary", GreatFeast},
	ExaltationOfTheCross:   {"exaltationOfTheCross", GreatFeast},
	PresentationOfMary:     {"presentationOfMary", GreatFeast},
	NativityOfChrist:       {"nativityOfChrist", GreatFeast},

	// Great feasts outside the Twelve. The typikon marks them with the
	// same red cross, so they are feasts of the first rank, but they are
	// deliberately not on the list -- and a calendar that draws them at
	// Pascha's weight has stopped drawing the list. The fifth of them, the
	// Circumcision of the Lord on 1 January Julian, has no entry here at
	// all; adding it is holiday data, not categorization, and is left
	// alone.
	NativityOfJohn:          {"nativityOfJohn", MajorHoliday},
	FeastOfPeterAndPaul:     {"feastOfPeterAndPaul", MajorHoliday},
	BeheadingOfJohn:         {"beheadingOfJohn", MajorHoliday},
	IntercessionOfTheotokos: {"intercessionOfTheotokos", MajorHoliday},

	// Named, not celebrated. Forgiveness Sunday is a Sunday of the
	// Triodion and not a feast: a calendar shows it because Great Lent
	// starts the next morning, and on the day itself the Sunday emphasis
	// applies anyway. Old New Year is not a religious entry at all --
	// orthodoxFixedHolidays says so at length and then goes to some
	// trouble to keep it on 1 January Julian for that exact reason, which
	// left '@' on it as the one mark contradicting its own comment.
	ForgivenessSunday: {"forgivenessSunday", MinorHoliday},
	OldNewYear:        {"oldNewYear", MinorHoliday},

	// Holy Week, ranked the way the East ranks it. The typikon puts these
	// days above every feast of the year, but not as feasts: Great Friday
	// is the strictest fast there is. Putting them in GreatFeast would
	// break the one property that level has -- that it is the closed list
	// above and nothing else -- so they sit where Ash Wednesday sits in
	// the Western half, one step down and for the same reason.
	GreatThursday: {"greatThursday", MajorHoliday},
	GreatFriday:   {"greatFriday", MajorHoliday},
	GreatSaturday: {"greatSaturday", MajorHoliday},

	// The remaining great feast outside the Twelve, and the days a
	// calendar of this tradition prints without their being feasts:
	// the two eves and the first day of Great Lent. Clean Monday is a
	// public holiday in Greece and Cyprus and none of that is visible
	// here -- a civil day off belongs to whoever knows which country
	// the reader is in.
	CircumcisionOfChrist: {"circumcisionOfChrist", MajorHoliday},
	StNicholas:           {"stNicholas", MajorHoliday},

	// St George keeps 23 April except when Pascha takes the day off him;
	// see stGeorgeRaw, which is where his date is decided.
	StGeorge:     {"stGeorge", MajorHoliday},
	CleanMonday:  {"cleanMonday", MinorHoliday},
	NativityEve:  {"nativityEve", MinorHoliday},
	TheophanyEve: {"theophanyEve", MinorHoliday},

	// The Triduum and the solemnities the Western year turns on. Easter
	// and Christmas anchor the two cycles, Epiphany closes the second, and
	// Holy Thursday and Good Friday are the Triduum itself, which the
	// Roman table of liturgical days puts above every other day of the
	// year.
	PalmSundayWestern:        {"palmSundayWestern", GreatFeast},
	HolyThursday:             {"holyThursday", GreatFeast},
	GoodFriday:               {"goodFriday", GreatFeast},
	EasterDayWestern:         {"easterDayWestern", GreatFeast},
	AscensionOfChristWestern: {"ascensionOfChristWestern", GreatFeast},
	PentecostWestern:         {"pentecostWestern", GreatFeast},
	EpiphanyWestern:          {"epiphanyWestern", GreatFeast},
	ChristmasWestern:         {"christmasWestern", GreatFeast},

	// Solemnities below that summit, plus two days that are here for
	// opposite reasons: Ash Wednesday outranks every solemnity in
	// precedence but is a fast rather than a feast, and Easter Monday
	// ranks that high only as a day of the Easter octave -- it is not
	// Easter.
	AshWednesday:         {"ashWednesday", MajorHoliday},
	EasterMonday:         {"easterMonday", MajorHoliday},
	CorpusChristi:        {"corpusChristi", MajorHoliday},
	MaryMotherOfGod:      {"maryMotherOfGod", MajorHoliday},
	AnnunciationWestern:  {"annunciationWestern", MajorHoliday},
	AssumptionOfMary:     {"assumptionOfMary", MajorHoliday},
	AllSaintsDay:         {"allSaintsDay", MajorHoliday},
	ImmaculateConception: {"immaculateConception", MajorHoliday},

	// The only entry the Roman calendar ranks a Feast rather than a
	// Solemnity, and the one place where the two traditions genuinely
	// disagree instead of where we have guessed: the same event is one of
	// the Twelve in the East (PresentationOfJesus, above) and two ranks
	// lower in the West. Each side is marked as its own side marks it,
	// which is the whole reason the entries were split in two.
	CandlemasWestern: {"candlemasWestern", MinorHoliday},

	// Holy Saturday completes the Triduum, which is why it joins the two
	// days already at the top rather than the solemnities below them.
	HolySaturday: {"holySaturday", GreatFeast},

	// Solemnities and the days around them. Whit Monday and Trinity
	// Sunday are of the Pentecost cycle what Easter Monday is of the
	// paschal one; All Souls' outranks a Sunday in the Roman table of
	// liturgical days, which is where its weight comes from and not from
	// how loudly it is kept.
	PentecostMonday: {"pentecostMonday", MajorHoliday},
	TrinitySunday:   {"trinitySunday", MajorHoliday},
	AllSoulsDay:     {"allSoulsDay", MajorHoliday},

	// Named, not ranked. Shrove Tuesday is the biggest street festival on
	// the planet in some countries and carries no liturgical rank at all
	// in any of them; St Stephen and St Nicholas are a feast and an
	// optional memorial, both below a solemnity, whatever the shops say.
	ShroveTuesday:       {"shroveTuesday", MinorHoliday},
	StNicholasWestern:   {"stNicholasWestern", MinorHoliday},
	ChristmasEveWestern: {"christmasEveWestern", MinorHoliday},
	StStephen:           {"stStephen", MinorHoliday},

	// The secular levels answer a different question from the religious
	// ones, because no church ranks these days: MajorHoliday is a day most
	// of the world stops for, or a custom kept loudly nearly everywhere;
	// MinorHoliday is a day that is observed rather than celebrated.
	//
	// Read that way, two entries were in the wrong place and one was
	// missing. Women's Day and Children's Day sat at MajorHoliday, which
	// is true where they are days off -- the post-Soviet world, and China
	// for the first of June -- and is the view of a calendar written from
	// inside one region. Labour Day was absent altogether while being a
	// public holiday in most countries on Earth, which is as central as a
	// secular date gets.
	NewYear:         {"newYear", MajorHoliday},
	NewYearsEve:     {"newYearsEve", MajorHoliday},
	StValentinesDay: {"stValentinesDay", MajorHoliday},
	FoolsDay:        {"foolsDay", MajorHoliday},
	LabourDay:       {"labourDay", MajorHoliday},
	Halloween:       {"halloween", MajorHoliday},

	// Observed, not celebrated: the international days that have a public
	// presence outside the institutions that declared them. The many that
	// have none are deliberately not here -- some 180 fixed dates carry a
	// United Nations observance, and a calendar that marked them all would
	// have marked every second day and said nothing by doing it.
	MotherLanguageDay:          {"motherLanguageDay", MinorHoliday},
	WomensDay:                  {"womensDay", MinorHoliday},
	HappinessDay:               {"happinessDay", MinorHoliday},
	Nowruz:                     {"nowruz", MinorHoliday},
	WaterDay:                   {"waterDay", MinorHoliday},
	HealthDay:                  {"healthDay", MinorHoliday},
	SpaceFlightDay:             {"spaceFlightDay", MinorHoliday},
	EarthDay:                   {"earthDay", MinorHoliday},
	BookDay:                    {"bookDay", MinorHoliday},
	PressFreedomDay:            {"pressFreedomDay", MinorHoliday},
	FamilyDay:                  {"familyDay", MinorHoliday},
	ChildrensDay:               {"childrensDay", MinorHoliday},
	EnvironmentDay:             {"environmentDay", MinorHoliday},
	OceansDay:                  {"oceansDay", MinorHoliday},
	RefugeeDay:                 {"refugeeDay", MinorHoliday},
	YogaDay:                    {"yogaDay", MinorHoliday},
	SysadminsDay:               {"sysadminsDay", MinorHoliday},
	FriendshipDay:              {"friendshipDay", MinorHoliday},
	YouthDay:                   {"youthDay", MinorHoliday},
	LiteracyDay:                {"literacyDay", MinorHoliday},
	ProgrammersDay:             {"programmersDay", MinorHoliday},
	PeaceDay:                   {"peaceDay", MinorHoliday},
	OlderPersonsDay:            {"olderPersonsDay", MinorHoliday},
	TeachersDay:                {"teachersDay", MinorHoliday},
	FoodDay:                    {"foodDay", MinorHoliday},
	UnitedNationsDay:           {"unitedNationsDay", MinorHoliday},
	ScienceDay:                 {"scienceDay", MinorHoliday},
	ToleranceDay:               {"toleranceDay", MinorHoliday},
	WorldChildrensDay:          {"worldChildrensDay", MinorHoliday},
	EndViolenceAgainstWomenDay: {"endViolenceAgainstWomenDay", MinorHoliday},
	AidsDay:                    {"aidsDay", MinorHoliday},
	HumanRightsDay:             {"humanRightsDay", MinorHoliday},
}

// holidayCounterparts pairs the entries that name the same feast on the
// two sides of the schism. The pair is the fact worth writing down; which
// side an entry is on is read off it (see Rite), so the two cannot drift
// apart the way two lists would.
//
// Only these need telling apart. A feast the other tradition does not
// keep -- All Saints, the Intercession, Ash Wednesday -- is unambiguous
// under any tradition, and marking it would say there is something to
// distinguish it from.
var holidayCounterparts = [...]struct{ eastern, western HolidayID }{
	{EasterDay, EasterDayWestern},
	{PalmSunday, PalmSundayWestern},
	{GreatThursday, HolyThursday},
	{GreatFriday, GoodFriday},
	{GreatSaturday, HolySaturday},
	{AscensionOfChrist, AscensionOfChristWestern},
	{Pentecost, PentecostWestern},
	{TheophanyOfChrist, EpiphanyWestern},
	{PresentationOfJesus, CandlemasWestern},
	{Annunciation, AnnunciationWestern},
	{DormitionOfMary, AssumptionOfMary},
	{NativityOfChrist, ChristmasWestern},
	{NativityEve, ChristmasEveWestern},
	{StNicholas, StNicholasWestern},
}

// The rite keys, which are catalog key suffixes and not display text:
// "holiday.rite."+rite is the word a language puts in the qualifier.
const (
	riteEastern = "eastern"
	riteWestern = "western"
)

var holidayRites = func() map[HolidayID]string {
	m := make(map[HolidayID]string, 2*len(holidayCounterparts))
	for _, pair := range holidayCounterparts {
		m[pair.eastern] = riteEastern
		m[pair.western] = riteWestern
	}
	return m
}()

// Rite returns the stable key suffix naming which tradition id belongs to
// -- "eastern" or "western" -- when the other tradition has an entry for
// the same feast, and "" when it has none.
//
// It exists because the qualifier in "Pascha (Orthodox)" is only
// information while both traditions are on the same calendar, which is one
// of five ways this module can be asked for holidays. The names carried it
// unconditionally once, so four of those five printed a distinction
// against nothing -- and, inside one tradition, printed it on some entries
// and not others, which reads as those entries being the odd ones. The
// name is bare now and names.HolidayRite adds the qualifier where the
// caller says it means something.
func (id HolidayID) Rite() string { return holidayRites[id] }

// Key returns id's stable, locale-independent catalog key suffix, looked
// up as "holiday."+key in the active language. The computation layer
// emits this key, never localized text; see HolidayName in names.go.
func (id HolidayID) Key() string { return holidayTable[id].key }

// Category returns id's display category.
func (id HolidayID) Category() HolidayCategory { return holidayTable[id].category }

type dayHoliday struct {
	day int
	id  HolidayID
}

// orthodoxHolidayMonths lists fixed-date Orthodox feasts per month
// (1=January), ported from Holidays.hs orthodoxHolidayMonths.
var orthodoxHolidayMonths = [12][]dayHoliday{
	{{1, CircumcisionOfChrist}, {1, OldNewYear}, {5, TheophanyEve}, {6, TheophanyOfChrist}},
	{{2, PresentationOfJesus}},
	{{25, Annunciation}},
	{},
	{},
	{{24, NativityOfJohn}, {29, FeastOfPeterAndPaul}},
	{},
	{{6, TransfigurationOfJesus}, {15, DormitionOfMary}, {29, BeheadingOfJohn}},
	{{8, NativityOfMary}, {14, ExaltationOfTheCross}},
	{{1, IntercessionOfTheotokos}},
	{{21, PresentationOfMary}},
	{{6, StNicholas}, {24, NativityEve}, {25, NativityOfChrist}},
}

// westernHolidayMonths lists fixed-date Western (Catholic) feasts per
// month (1=January), keyed to the Gregorian calendar -- the Western
// counterpart to orthodoxHolidayMonths, which is keyed to Julian dates.
// Not a port: the original Haskell/Rust references only ever implemented
// the Orthodox calendar (confirmed by grepping both for "western"/
// "catholic"/"gregorian easter" -- nothing found; even the CLI help text
// says "-e ... date of Orthodox Easter").
var westernHolidayMonths = [12][]dayHoliday{
	{{1, MaryMotherOfGod}, {6, EpiphanyWestern}},
	{{2, CandlemasWestern}},
	{{25, AnnunciationWestern}},
	{},
	{},
	{},
	{},
	{{15, AssumptionOfMary}},
	{},
	{},
	{{1, AllSaintsDay}, {2, AllSoulsDay}},
	{{6, StNicholasWestern}, {8, ImmaculateConception}, {24, ChristmasEveWestern},
		{25, ChristmasWestern}, {26, StStephen}},
}

// secularHolidayMonths lists fixed-date secular holidays per month. The
// original of this table (Holidays.hs secularHolidayMonths) is still
// recognisable in it, minus the regional weighting it carried and plus the
// dates the world outside that region keeps -- see the membership rule at
// LabourDay's declaration.
var secularHolidayMonths = [12][]dayHoliday{
	{{1, NewYear}},
	{{14, StValentinesDay}, {21, MotherLanguageDay}},
	{{8, WomensDay}, {20, HappinessDay}, {21, Nowruz}, {22, WaterDay}},
	{{1, FoolsDay}, {7, HealthDay}, {12, SpaceFlightDay}, {22, EarthDay}, {23, BookDay}},
	{{1, LabourDay}, {3, PressFreedomDay}, {15, FamilyDay}},
	{{1, ChildrensDay}, {5, EnvironmentDay}, {8, OceansDay}, {20, RefugeeDay}, {21, YogaDay}},
	{{30, FriendshipDay}},
	{{12, YouthDay}},
	{{8, LiteracyDay}, {21, PeaceDay}},
	{{1, OlderPersonsDay}, {5, TeachersDay}, {16, FoodDay}, {24, UnitedNationsDay}, {31, Halloween}},
	{{10, ScienceDay}, {16, ToleranceDay}, {20, WorldChildrensDay}, {25, EndViolenceAgainstWomenDay}},
	{{1, AidsDay}, {10, HumanRightsDay}, {31, NewYearsEve}},
}

// yearDayHolidays lists holidays keyed by day-of-year, ported from
// Holidays.hs yearDayHolidays (day 256 = Programmers' Day).
var yearDayHolidays = []dayHoliday{
	{256, ProgrammersDay},
}

type monthWeekdayHoliday struct {
	month, weekday int
	occurrence     int // Nth occurrence of weekday in month; negative counts from the end
	id             HolidayID
}

// monthWeekdayHolidays lists holidays keyed by Nth weekday-of-month,
// ported from Holidays.hs monthDayHolidays: a negative occurrence counts
// back from the end of the month, so -1 is "the last Friday of July".
var monthWeekdayHolidays = []monthWeekdayHoliday{
	{month: 7, weekday: 5, occurrence: -1, id: SysadminsDay},
}

// holidaysFromList returns every entry of list falling on day. A date
// carries as many observances as the table gives it -- the tables here
// happen to hold one apiece today, but nothing about them says so, and
// a list that stopped at the first match would drop the rest silently
// the day a second entry is added.
func holidaysFromList(day int, list []dayHoliday) []HolidayID {
	var out []HolidayID
	for _, h := range list {
		if h.day == day {
			out = append(out, h.id)
		}
	}
	return out
}

// alexandrianEasterJulianRaw computes the raw (signed, calendar-system-
// agnostic) day count of Orthodox Easter for year y of era e, by the
// Alexandrian paschalion, expressed in the Julian calendar. Ported from
// Holidays.hs alexandrianEaster's Julian case.
func alexandrianEasterJulianRaw(e calendar.Era, y int64) int64 {
	var my int64
	if e == calendar.AnnoDomini {
		my = y % 19
	} else {
		my = (19 - (y-1)%19) % 19
	}
	base := int64((calendar.MustNew(calendar.Julian, e, y, 3, 21)).RataDie())
	fullMoon := base + (my*19+15)%30
	wd := int64(calendar.RataDie(fullMoon).Weekday()) + 1 // 1..7, Monday..Sunday
	fix := int64(7)
	if wd != 7 {
		fix = 7 - wd
	}
	return fullMoon + fix
}

// AlexandrianEaster returns Orthodox Easter for Julian year y of era e, in the
// Julian calendar — the paschalion is defined on the Julian calendar, and a
// Julian year always has exactly one. To see it in another system, re-express
// the result by raw day (its instant is system-independent); to ask which
// Easter(s) fall in a civil year of another calendar, use OrthodoxEastersIn,
// which is the form that stays correct when that count is not one.
func AlexandrianEaster(e calendar.Era, y int64) calendar.Date {
	return calendar.RataDie(alexandrianEasterJulianRaw(e, y)).In(calendar.Julian)
}

// OrthodoxEastersIn returns every Orthodox Easter whose date falls within
// civil year y, era e, of calendar system c, each expressed in c at the same
// raw day as its native Julian instant, in chronological order. Normally that
// is exactly one, but the result is correct in the proleptic edge cases the
// math permits: far from the epoch a foreign calendar's civil year can hold
// zero or two Easters, because the Julian paschalion drifts against the other
// systems (the first two-Easter Gregorian year is AD 33809). The date-driven
// holiday detection (orthodoxHolidays) never needs this — it works per day in
// the native calendar — but a "give me Easter of year Y in calendar C" query
// must be able to answer none or two.
func OrthodoxEastersIn(c calendar.System, e calendar.Era, y int64) []calendar.Date {
	return eastersInWindow(c, calendar.Julian, e, y, func(ay int64) int64 {
		ea, ya := calendar.FromAstronomicalYear(ay)
		return alexandrianEasterJulianRaw(ea, ya)
	})
}

// eastersInWindow collects every Easter (computed by easterRawAstro, indexed
// by astronomical year) whose raw day falls within [1 Jan, 31 Dec] of civil
// year y, era e, of system c. nat is the calendar the paschalion is defined on
// (Julian for Orthodox, Gregorian for Western); the candidate years are the
// native-calendar years overlapping the window (a one-to-three year span), so
// the result is the exact set of in-window Easters — zero, one, or two.
func eastersInWindow(c, nat calendar.System, e calendar.Era, y int64, easterRawAstro func(int64) int64) []calendar.Date {
	start := int64((calendar.MustNew(c, e, y, 1, 1)).RataDie())
	end := int64((calendar.MustNew(c, e, y, 12, 31)).RataDie())
	lo := calendar.RataDie(start).In(nat)
	hi := calendar.RataDie(end).In(nat)
	loAY := calendar.AstronomicalYear(lo.Era(), lo.Year())
	hiAY := calendar.AstronomicalYear(hi.Era(), hi.Year())

	var out []calendar.Date
	for ay := loAY - 1; ay <= hiAY+1; ay++ {
		// The scan reaches one year past each end on purpose, and at the
		// very edge of the supported range that year does not exist: both
		// paschalions build a date to compute from, so probing year
		// MaxYear+1 panicked inside MustNew rather than returning
		// nothing. The window of the last representable year can
		// therefore miss an Easter belonging to a year this calendar
		// cannot name -- which is what MaxYear already means everywhere
		// else, and is the answer the caller can act on.
		if !representableAstronomicalYear(ay) {
			continue
		}
		raw := easterRawAstro(ay)
		if raw >= start && raw <= end {
			out = append(out, calendar.RataDie(raw).In(c))
		}
	}
	return out
}

// representableAstronomicalYear reports whether ay names a year calendar.New
// accepts: 1..MaxYear in either era, which is 1..MaxYear astronomically for
// AD and 0 down to -(MaxYear-1) for BC.
func representableAstronomicalYear(ay int64) bool {
	return ay >= -(calendar.MaxYear-1) && ay <= calendar.MaxYear
}

// representableYear reports whether y is an era-relative year calendar.New
// accepts. Date.Year() is era-relative and never below 1, so what this
// really asks is whether a conversion has carried a date past the top of
// the range -- which it can, because the three calendars are hundreds of
// days apart at the edges.
func representableYear(y int64) bool {
	return y >= 1 && y <= calendar.MaxYear
}

// orthodoxHolidaysIn returns the Orthodox feasts falling on date, with the
// movable ones computed from the Alexandrian paschalion and the fixed ones
// read in calendar fixedIn.
//
// fixedIn is the whole difference between the two Orthodox traditions, and
// it is a parameter rather than two functions because the paschalion is not
// what separates them: the New Calendarist churches re-keyed the fixed
// feasts to the Revised Julian calendar and left Easter exactly where it
// was. Christmas moves from 7 to 25 December; Easter does not move at all.
func orthodoxHolidaysIn(date calendar.Date, fixedIn calendar.System) []HolidayID {
	ddr := int64(date.RataDie())
	jd := calendar.RataDie(ddr).In(calendar.Julian)
	// A date at the very edge of the range can sit in a Julian year past
	// MaxYear -- the calendars are hundreds of days apart out there -- and
	// the paschalion has to build a date to compute from, so there is no
	// Easter to measure against and the movable feasts are simply not
	// computed. The fixed ones are table lookups and still are. The same
	// guard stands in westernHolidays, for the same reason on the other
	// side.
	if !representableYear(jd.Year()) {
		return orthodoxFixedHolidays(ddr, fixedIn)
	}
	easter := int64(AlexandrianEaster(jd.Era(), jd.Year()).RataDie())

	var movable []HolidayID
	switch ddr {
	case easter - 49:
		movable = []HolidayID{ForgivenessSunday}
	case easter - 48:
		movable = []HolidayID{CleanMonday}
	case easter - 7:
		movable = []HolidayID{PalmSunday}
	case easter - 3:
		movable = []HolidayID{GreatThursday}
	case easter - 2:
		movable = []HolidayID{GreatFriday}
	case easter - 1:
		movable = []HolidayID{GreatSaturday}
	case easter:
		movable = []HolidayID{EasterDay}
	case easter + 39:
		movable = []HolidayID{AscensionOfChrist}
	case easter + 49:
		movable = []HolidayID{Pentecost}
	}

	if day, ok := stGeorgeRaw(ddr, easter, fixedIn); ok && ddr == day {
		movable = append(movable, StGeorge)
	}

	return append(movable, orthodoxFixedHolidays(ddr, fixedIn)...)
}

// stGeorgeRaw returns the raw day St George is kept in the year raw day ddr
// falls in, read in calendar fixedIn.
//
// It is 23 April, except that a martyr's feast cannot be celebrated inside
// Holy Week: when 23 April falls on or before Pascha the typikon transfers
// the feast to Bright Monday, and both Greek and Slavic practice do it. The
// case is not rare -- a late Pascha puts 23 April on Great Friday or Great
// Saturday -- and without the rule this calendar would print St George
// inside Holy Week and, in the years the two coincide, on Pascha itself.
//
// So St George is not in orthodoxHolidayMonths at all. That table maps a
// date to an ID, and this feast's date is a function of the paschalion --
// the same reason Old New Year is special-cased in the other direction.
// The year is reported rather than assumed: at the very edge of the
// supported range a date can sit in a year the calendar it is read in
// cannot name -- 31 December 100000 Gregorian is year 100001 of the
// Revised Julian -- and there is then no 23 April to compare against and
// no feast to place. Every other fixed feast reaches its date through a
// table lookup, which cannot fail; this one has to build a date, which
// can.
func stGeorgeRaw(ddr, easter int64, fixedIn calendar.System) (int64, bool) {
	d := calendar.RataDie(ddr).In(fixedIn)
	april23, err := calendar.New(fixedIn, d.Era(), d.Year(), 4, 23)
	if err != nil {
		return 0, false
	}
	if int64(april23.RataDie()) <= easter {
		return easter + 1, true
	}
	return int64(april23.RataDie()), true
}

// orthodoxFixedHolidays looks the fixed feasts of raw day ddr up in
// calendar fixedIn.
//
// Old New Year is the exception, and stays on 1 January Julian whatever
// fixedIn is. It sits in orthodoxHolidayMonths because the original put it
// there, but it is not a feast: it is the civil Julian New Year as kept by
// people whose civil calendar is Gregorian. Re-keying it the way a feast is
// re-keyed would land it on 1 January Gregorian, where it would be neither
// old nor a separate day from New Year.
func orthodoxFixedHolidays(ddr int64, fixedIn calendar.System) []HolidayID {
	fd := calendar.RataDie(ddr).In(fixedIn)

	var out []HolidayID
	for _, id := range holidaysFromList(int(fd.Day()), orthodoxHolidayMonths[fd.Month()-1]) {
		if id != OldNewYear || fixedIn == calendar.Julian {
			out = append(out, id)
		}
	}
	if fixedIn != calendar.Julian {
		jd := calendar.RataDie(ddr).In(calendar.Julian)
		for _, id := range holidaysFromList(int(jd.Day()), orthodoxHolidayMonths[jd.Month()-1]) {
			if id == OldNewYear {
				out = append(out, id)
			}
		}
	}
	return out
}

// floorDiv/floorMod are integer division/modulo rounding toward negative
// infinity (Go's built-in / and % truncate toward zero instead), needed
// for westernEasterGregorianRaw to stay correct for negative astronomical
// years (BC) -- the same floor semantics Haskell's div/mod already give
// for free, which is what alexandrianEasterJulianRaw's era-branching above
// works around not having in Go.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

func floorMod(a, b int64) int64 {
	return a - floorDiv(a, b)*b
}

// westernEasterGregorianRaw computes the raw day count of Western
// (Catholic/Gregorian) Easter for astronomical year ay (1 AD -> 1, 1 BC
// -> 0, 2 BC -> -1, ... -- see calendar.AstronomicalYear), via the "Anonymous
// Gregorian algorithm" (Gauss/Meeus computus). This is not a port: unlike
// AlexandrianEaster, neither Refs/Calendar/Holidays.hs nor
// Refs/Rust/date.rs implement a Western Easter at all -- both only ever
// computed the Orthodox (Alexandrian/Julian) paschalion. The algorithm is
// normally stated for positive Gregorian years; floorDiv/floorMod (rather
// than Go's truncating /, %) make it produce the right answer for
// negative ay too, the same pure-proleptic extension the existing
// Orthodox code and timescale's calendar math already apply everywhere else.
func westernEasterGregorianRaw(ay int64) int64 {
	a := floorMod(ay, 19)
	b := floorDiv(ay, 100)
	c := floorMod(ay, 100)
	d := floorDiv(b, 4)
	bMod4 := floorMod(b, 4)
	f := floorDiv(b+8, 25)
	g := floorDiv(b-f+1, 3)
	h := floorMod(19*a+b-d-g+15, 30)
	i := floorDiv(c, 4)
	k := floorMod(c, 4)
	l := floorMod(32+2*bMod4+2*i-h-k, 7)
	m := floorDiv(a+11*h+22*l, 451)
	month := floorDiv(h+l-7*m+114, 31)
	day := floorMod(h+l-7*m+114, 31) + 1

	era, year := calendar.AnnoDomini, ay
	if ay <= 0 {
		era, year = calendar.BeforeChrist, 1-ay
	}
	return int64((calendar.MustNew(calendar.Gregorian, era, year, uint8(month), uint8(day))).RataDie())
}

// WesternEaster returns Western (Catholic) Easter for Gregorian year y of era
// e, in the Gregorian calendar — the computus is defined on the Gregorian
// calendar, and a Gregorian year always has exactly one. The Gregorian
// counterpart to AlexandrianEaster; for the civil-year-in-another-system query
// (which can be none or two), use WesternEastersIn.
func WesternEaster(e calendar.Era, y int64) calendar.Date {
	return calendar.RataDie(westernEasterGregorianRaw(calendar.AstronomicalYear(e, y))).In(calendar.Gregorian)
}

// WesternEastersIn returns every Western Easter whose date falls within civil
// year y, era e, of calendar system c — the Western counterpart to
// OrthodoxEastersIn (0, 1, or 2, in chronological order; the computus is
// defined on the Gregorian calendar).
func WesternEastersIn(c calendar.System, e calendar.Era, y int64) []calendar.Date {
	return eastersInWindow(c, calendar.Gregorian, e, y, westernEasterGregorianRaw)
}

// westernHolidays returns the Western (Catholic) feasts (fixed-date and
// movable) falling on date. Movable feasts are computed relative to
// Western Easter of the corresponding Gregorian-calendar year -- the
// Western counterpart to orthodoxHolidays, which uses Julian dates
// throughout instead.
func westernHolidays(date calendar.Date) []HolidayID {
	gd := date
	if date.System() != calendar.Gregorian {
		gd = date.RataDie().In(calendar.Gregorian)
	}

	ddr := int64(gd.RataDie())
	fixed := holidaysFromList(int(gd.Day()), westernHolidayMonths[gd.Month()-1])
	if !representableYear(gd.Year()) {
		return fixed // see orthodoxHolidaysIn: no nameable year, no paschalion
	}
	easter := int64(WesternEaster(gd.Era(), gd.Year()).RataDie())

	var movable []HolidayID
	switch ddr {
	case easter - 47:
		movable = []HolidayID{ShroveTuesday}
	case easter - 46:
		movable = []HolidayID{AshWednesday}
	case easter - 7:
		movable = []HolidayID{PalmSundayWestern}
	case easter - 3:
		movable = []HolidayID{HolyThursday}
	case easter - 2:
		movable = []HolidayID{GoodFriday}
	case easter - 1:
		movable = []HolidayID{HolySaturday}
	case easter:
		movable = []HolidayID{EasterDayWestern}
	case easter + 1:
		movable = []HolidayID{EasterMonday}
	case easter + 39:
		movable = []HolidayID{AscensionOfChristWestern}
	case easter + 49:
		movable = []HolidayID{PentecostWestern}
	case easter + 50:
		movable = []HolidayID{PentecostMonday}
	case easter + 56:
		movable = []HolidayID{TrinitySunday}
	case easter + 60:
		movable = []HolidayID{CorpusChristi}
	}

	return append(movable, fixed...)
}

// secularHolidays returns the fixed-date secular holidays falling on
// date's day/month, ported from Holidays.hs secularHolidayList.
func secularHolidays(date calendar.Date) []HolidayID {
	return holidaysFromList(int(date.Day()), secularHolidayMonths[date.Month()-1])
}

// holidaysByYearDay returns holidays keyed by day-of-year, ported from
// Holidays.hs holidayListByYearDay.
func holidaysByYearDay(dayOfYear int64) []HolidayID {
	var out []HolidayID
	for _, h := range yearDayHolidays {
		if int64(h.day) == dayOfYear {
			out = append(out, h.id)
		}
	}
	return out
}

// holidaysByMonthWeekday returns holidays keyed by Nth weekday-of-month
// (e.g. "the last Friday of July"), ported from Holidays.hs
// holidayListByMonthWeekDay. month/day identify the date being checked;
// numDays is the number of days in that month; firstMonday is 2 minus the
// 1..7 (Monday..Sunday) weekday of that month's 1st (see Calendar.hs
// descOfDate's msd/firstmon, reused here so callers don't need to know
// the 1..7 weekday convention).
func holidaysByMonthWeekday(month, day int, numDays, firstMonday int64) []HolidayID {
	firstOccurrence := func(weekday int) int64 {
		fmpd := firstMonday + int64(weekday) - 1
		if fmpd >= 1 {
			return fmpd
		}
		return fmpd + 7
	}
	lastOccurrence := func(weekday int) int64 {
		n := firstOccurrence(weekday)
		for n+7 <= numDays {
			n += 7
		}
		return n
	}
	nthOccurrence := func(weekday, n int) int64 {
		d := firstOccurrence(weekday)
		for i := 1; i < n; i++ {
			d += 7
		}
		return d
	}
	nthFromEnd := func(weekday, n int) int64 {
		d := lastOccurrence(weekday)
		for i := 1; i < n; i++ {
			d -= 7
		}
		return d
	}

	var out []HolidayID
	for _, h := range monthWeekdayHolidays {
		if h.month != month {
			continue
		}
		var occursOn int64
		if h.occurrence > 0 {
			occursOn = nthOccurrence(h.weekday, h.occurrence)
		} else {
			occursOn = nthFromEnd(h.weekday, -h.occurrence)
		}
		if int64(day) == occursOn {
			out = append(out, h.id)
		}
	}
	return out
}

// HolidaysFor returns every religious and secular holiday falling on date.
// tradition selects the religious reckoning; fixed civil, day-of-year and
// Nth-weekday observances are always included. An unknown tradition behaves
// like TraditionNone, so callers handling untrusted text should validate it
// with Tradition.Valid before preserving it as a preference.
func HolidaysFor(date calendar.Date, tradition Tradition) []HolidayID {
	dayOfYear := date.DayOfYear()
	monthStart := date.FirstOfMonth()
	monthStartDOW := int64(monthStart.Weekday()) + 1
	firstMonday := 2 - monthStartDOW
	numDays := calendar.MonthDays(date.System(), date.Era(), date.Year(), date.Month())

	var holidays []HolidayID
	switch tradition {
	case TraditionOrthodox, TraditionBoth:
		holidays = append(holidays, orthodoxHolidaysIn(date, calendar.Julian)...)
	case TraditionOrthodoxRevised:
		holidays = append(holidays, orthodoxHolidaysIn(date, calendar.RevisedJulian)...)
	}
	if tradition == TraditionBoth || tradition == TraditionWestern {
		holidays = append(holidays, westernHolidays(date)...)
	}
	holidays = append(holidays, secularHolidays(date)...)
	holidays = append(holidays, holidaysByYearDay(dayOfYear)...)
	holidays = append(holidays, holidaysByMonthWeekday(
		int(date.Month()), int(date.Day()), numDays, firstMonday,
	)...)
	return holidays
}
