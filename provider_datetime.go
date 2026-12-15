package faker

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

var centuries = []string{
	"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X",
	"XI", "XII", "XIII", "XIV", "XV", "XVI", "XVII", "XVIII", "XIX", "XX", "XXI",
}

// SetDefaultTimezone sets the generator's default timezone location for
// DateTime methods. Passing nil resets it to UTC.
//
// PHP equivalent: Faker\Provider\DateTime::setDefaultTimezone.
func (g *Generator) SetDefaultTimezone(loc *time.Location) {
	if loc == nil {
		g.defaultTZ = time.UTC
		g.defaultTZName = ""
		return
	}
	g.defaultTZ = loc
	g.defaultTZName = loc.String()
}

// SetDefaultTimezoneName loads the named IANA timezone and sets it as the
// generator's default timezone. Passing "" resets it to UTC.
func (g *Generator) SetDefaultTimezoneName(name string) error {
	if name == "" {
		g.defaultTZ = time.UTC
		g.defaultTZName = ""
		return nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("%w: invalid timezone %q: %v", ErrInvalidArgument, name, err)
	}
	g.defaultTZ = loc
	g.defaultTZName = name
	return nil
}

// DefaultTimezoneName returns the configured default timezone name, or "" if
// none was set explicitly.
//
// PHP equivalent: Faker\Provider\DateTime::getDefaultTimezone.
func (g *Generator) DefaultTimezoneName() string {
	return g.defaultTZName
}

func (g *Generator) resolveMaxTime(maxTime []time.Time) time.Time {
	if len(maxTime) > 0 && !maxTime[0].IsZero() {
		return maxTime[0]
	}
	return g.now()
}

func (g *Generator) resolveTZ(tz []*time.Location) *time.Location {
	if len(tz) > 0 && tz[0] != nil {
		return tz[0]
	}
	if g.defaultTZ != nil {
		return g.defaultTZ
	}
	return time.UTC
}

// UnixTime returns a random Unix timestamp between 1970-01-01T00:00:00Z and
// max (default now).
//
// PHP equivalent: Faker\Provider\DateTime::unixTime.
func (g *Generator) UnixTime(max ...time.Time) int64 {
	return g.rng.IntRange(0, g.resolveMaxTime(max).Unix())
}

// DateTime returns a random [time.Time] between 1970-01-01T00:00:00Z and max
// (default now) in the generator's default timezone.
//
// PHP equivalent: Faker\Provider\DateTime::dateTime.
func (g *Generator) DateTime(max ...time.Time) time.Time {
	return time.Unix(g.UnixTime(max...), 0).In(g.defaultTZ)
}

// DateTimeIn returns a random [time.Time] between 1970-01-01 and max in tz.
//
// PHP equivalent: Faker\Provider\DateTime::dateTime($max, $timezone).
func (g *Generator) DateTimeIn(max time.Time, tz *time.Location) time.Time {
	return time.Unix(g.UnixTime(max), 0).In(g.resolveTZ([]*time.Location{tz}))
}

// DateTimeAD returns a random [time.Time] between 0001-01-01 and max (default
// now), matching PHP's 64-bit lower bound (-62135597361).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeAD.
func (g *Generator) DateTimeAD(max ...time.Time) time.Time {
	const minAD int64 = -62135597361
	ts := g.rng.IntRange(minAD, g.resolveMaxTime(max).Unix())
	return time.Unix(ts, 0).In(g.defaultTZ)
}

// ISO8601 returns a random ISO-8601 formatted datetime string matching PHP's
// DateTime::ISO8601 ("Y-m-d\TH:i:sO").
//
// PHP equivalent: Faker\Provider\DateTime::iso8601.
func (g *Generator) ISO8601(max ...time.Time) string {
	return g.Date(`Y-m-d\TH:i:sO`, max...)
}

// Date returns a random date formatted using PHP date() format tokens (defaults
// to "Y-m-d" when phpFormat is empty).
//
// PHP equivalent: Faker\Provider\DateTime::date.
func (g *Generator) Date(phpFormat string, max ...time.Time) string {
	if phpFormat == "" {
		phpFormat = "Y-m-d"
	}
	return formatPHPDate(g.DateTime(max...), phpFormat)
}

// Time returns a random time formatted using PHP date() format tokens (defaults
// to "H:i:s" when phpFormat is empty).
//
// PHP equivalent: Faker\Provider\DateTime::time.
func (g *Generator) Time(phpFormat string, max ...time.Time) string {
	if phpFormat == "" {
		phpFormat = "H:i:s"
	}
	return formatPHPDate(g.DateTime(max...), phpFormat)
}

// DateTimeBetween returns a random [time.Time] between start and end inclusive.
// Returns [ErrInvalidArgument] if start is after end.
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeBetween.
func (g *Generator) DateTimeBetween(start, end time.Time, tz ...*time.Location) (time.Time, error) {
	s, e := start.Unix(), end.Unix()
	if s > e {
		return time.Time{}, fmt.Errorf("%w: start date must be anterior to end date", ErrInvalidArgument)
	}
	ts := g.rng.IntRange(s, e)
	return time.Unix(ts, 0).In(g.resolveTZ(tz)), nil
}

// DateTimeInInterval returns a random [time.Time] between base and base+interval
// (handling both positive and negative intervals).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeInInterval.
func (g *Generator) DateTimeInInterval(base time.Time, interval time.Duration, tz ...*time.Location) time.Time {
	other := base.Add(interval)
	begin, end := base, other
	if other.Before(base) {
		begin, end = other, base
	}
	t, _ := g.DateTimeBetween(begin, end, tz...)
	return t
}

// DateTimeThisCentury returns a random [time.Time] between 100 years before now
// and max (default now).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeThisCentury.
func (g *Generator) DateTimeThisCentury(max ...time.Time) time.Time {
	start := g.now().AddDate(-100, 0, 0)
	t, _ := g.DateTimeBetween(start, g.resolveMaxTime(max))
	return t
}

// DateTimeThisDecade returns a random [time.Time] between 10 years before now
// and max (default now).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeThisDecade.
func (g *Generator) DateTimeThisDecade(max ...time.Time) time.Time {
	start := g.now().AddDate(-10, 0, 0)
	t, _ := g.DateTimeBetween(start, g.resolveMaxTime(max))
	return t
}

// DateTimeThisYear returns a random [time.Time] between January 1 of the
// current year and max (default now).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeThisYear.
func (g *Generator) DateTimeThisYear(max ...time.Time) time.Time {
	now := g.now().In(g.defaultTZ)
	start := time.Date(now.Year(), time.January, 1, 0, 0, 0, 0, g.defaultTZ)
	t, _ := g.DateTimeBetween(start, g.resolveMaxTime(max))
	return t
}

// DateTimeThisMonth returns a random [time.Time] between one month before now
// and max (default now).
//
// PHP equivalent: Faker\Provider\DateTime::dateTimeThisMonth.
func (g *Generator) DateTimeThisMonth(max ...time.Time) time.Time {
	start := g.now().AddDate(0, -1, 0)
	t, _ := g.DateTimeBetween(start, g.resolveMaxTime(max))
	return t
}

// AMPM returns "am" or "pm" from a random datetime up to max.
//
// PHP equivalent: Faker\Provider\DateTime::amPm.
func (g *Generator) AMPM(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "a")
}

// DayOfMonth returns a two-digit day of the month ("01".."31").
//
// PHP equivalent: Faker\Provider\DateTime::dayOfMonth.
func (g *Generator) DayOfMonth(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "d")
}

// DayOfWeek returns an English weekday name (for example "Tuesday").
//
// PHP equivalent: Faker\Provider\DateTime::dayOfWeek.
func (g *Generator) DayOfWeek(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "l")
}

// Month returns a two-digit month number ("01".."12").
//
// PHP equivalent: Faker\Provider\DateTime::month.
func (g *Generator) Month(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "m")
}

// MonthName returns an English month name (for example "September").
//
// PHP equivalent: Faker\Provider\DateTime::monthName.
func (g *Generator) MonthName(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "F")
}

// Year returns a four-digit year string (for example "1987").
//
// PHP equivalent: Faker\Provider\DateTime::year.
func (g *Generator) Year(max ...time.Time) string {
	return formatPHPDate(g.DateTime(max...), "Y")
}

// Century returns a Roman numeral century ("I" through "XXI").
//
// PHP equivalent: Faker\Provider\DateTime::century.
func (g *Generator) Century() string {
	return g.pickString(centuries)
}

// Timezone returns a random IANA timezone identifier, optionally filtered by
// an ISO 3166-1 alpha-2 country code.
//
// PHP equivalent: Faker\Provider\DateTime::timezone.
func (g *Generator) Timezone(countryCode ...string) (string, error) {
	if len(countryCode) > 0 && countryCode[0] != "" {
		cc := strings.ToUpper(countryCode[0])
		zones, ok := ianaTimezonesByCountry[cc]
		if !ok || len(zones) == 0 {
			return "", fmt.Errorf("%w: no timezones for country code %q", ErrInvalidArgument, countryCode[0])
		}
		return g.pickString(zones), nil
	}
	return g.pickString(ianaTimezonesAll), nil
}

// formatPHPDate formats t using standard PHP DateTime::format() specifiers.
func formatPHPDate(t time.Time, format string) string {
	var b strings.Builder
	b.Grow(len(format) + 8)
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c == '\\' && i+1 < len(format) {
			i++
			b.WriteByte(format[i])
			continue
		}
		switch c {
		case 'Y':
			fmt.Fprintf(&b, "%04d", t.Year())
		case 'y':
			fmt.Fprintf(&b, "%02d", t.Year()%100)
		case 'm':
			fmt.Fprintf(&b, "%02d", int(t.Month()))
		case 'n':
			b.WriteString(strconv.Itoa(int(t.Month())))
		case 'M':
			b.WriteString(t.Format("Jan"))
		case 'F':
			b.WriteString(t.Month().String())
		case 'd':
			fmt.Fprintf(&b, "%02d", t.Day())
		case 'j':
			b.WriteString(strconv.Itoa(t.Day()))
		case 'D':
			b.WriteString(t.Format("Mon"))
		case 'l':
			b.WriteString(t.Weekday().String())
		case 'w':
			b.WriteString(strconv.Itoa(int(t.Weekday())))
		case 'N':
			wd := int(t.Weekday())
			if wd == 0 {
				wd = 7
			}
			b.WriteString(strconv.Itoa(wd))
		case 'H':
			fmt.Fprintf(&b, "%02d", t.Hour())
		case 'G':
			b.WriteString(strconv.Itoa(t.Hour()))
		case 'h':
			h := t.Hour() % 12
			if h == 0 {
				h = 12
			}
			fmt.Fprintf(&b, "%02d", h)
		case 'g':
			h := t.Hour() % 12
			if h == 0 {
				h = 12
			}
			b.WriteString(strconv.Itoa(h))
		case 'i':
			fmt.Fprintf(&b, "%02d", t.Minute())
		case 's':
			fmt.Fprintf(&b, "%02d", t.Second())
		case 'a':
			if t.Hour() < 12 {
				b.WriteString("am")
			} else {
				b.WriteString("pm")
			}
		case 'A':
			if t.Hour() < 12 {
				b.WriteString("AM")
			} else {
				b.WriteString("PM")
			}
		case 'O':
			b.WriteString(t.Format("-0700"))
		case 'P':
			b.WriteString(t.Format("-07:00"))
		case 'T':
			b.WriteString(t.Format("MST"))
		case 'U':
			b.WriteString(strconv.FormatInt(t.Unix(), 10))
		case 'c':
			b.WriteString(t.Format("2006-01-02T15:04:05-07:00"))
		case 'r':
			b.WriteString(t.Format(time.RFC1123Z))
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
