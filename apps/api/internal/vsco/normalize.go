package vsco

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/itkujo/smile-nola/api/internal/schema"
)

func text(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// orNil sends null for blank text, which is what VSCO expects.
func orNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

var (
	ampm      = regexp.MustCompile(`(?i)\s*([ap])\.?\s*m?\.?\s*$`)
	colonTime = regexp.MustCompile(`^(\d{1,2}):(\d{2})$`)
	compact   = regexp.MustCompile(`^(\d{2})(\d{2})$`)
	bareHour  = regexp.MustCompile(`^(\d{1,2})$`)
)

// timeOfDay turns free text into HH:MM, or "" when it could be misread.
// "4:30" alone is refused: guessing AM for a PM ceremony is worse than a blank.
func timeOfDay(input string) string {
	s := schema.Trim(input)
	half := ""
	if m := ampm.FindStringSubmatchIndex(s); m != nil {
		half = strings.ToLower(s[m[2]:m[3]])
		s = schema.Trim(s[:m[0]])
	}
	certain := false
	m := colonTime.FindStringSubmatch(s)
	if m == nil {
		if m = compact.FindStringSubmatch(s); m != nil {
			certain = true
		} else if half != "" {
			if m = bareHour.FindStringSubmatch(s); m != nil {
				m = append(m, "0")
			}
		}
	}
	if m == nil {
		return ""
	}
	hour, _ := strconv.Atoi(m[1])
	minute, _ := strconv.Atoi(m[2])
	if minute > 59 {
		return ""
	}
	if half != "" {
		if hour < 1 || hour > 12 {
			return ""
		}
		hour %= 12
		if half == "p" {
			hour += 12
		}
	} else {
		leadingZero := len(m[1]) == 2 && m[1][0] == '0'
		if hour > 23 || !(certain || leadingZero || hour >= 12 || hour == 0) {
			return ""
		}
	}
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

var nonDigit = regexp.MustCompile(`[^0-9]`)

// phoneE164 returns a phone number as +<digits>, or "" when the country is unclear.
func phoneE164(input string) string {
	s := schema.Trim(input)
	d := nonDigit.ReplaceAllString(s, "")
	switch {
	case strings.HasPrefix(s, "+"):
		if len(d) >= 7 {
			return "+" + d
		}
	case len(d) == 10:
		return "+1" + d
	case len(d) == 11 && d[0] == '1':
		return "+" + d
	}
	return ""
}

var amount = regexp.MustCompile(`(\d+(?:\.\d+)?)(k)?`)

// budgetCents reads the top of a budget range such as "$1,000 — $5,000".
func budgetCents(input string) (int64, bool) {
	top, found := int64(0), false
	for _, m := range amount.FindAllStringSubmatch(strings.ReplaceAll(strings.ToLower(input), ",", ""), -1) {
		n, _ := strconv.ParseFloat(m[1], 64)
		if m[2] == "k" {
			n *= 1000
		}
		top, found = max(top, int64(math.Round(n*100))), true
	}
	return top, found
}

var occasions = []struct {
	re    *regexp.Regexp
	label string
}{
	{regexp.MustCompile(`(?i)wedding`), "Wedding"},
	{regexp.MustCompile(`(?i)reception`), "Reception"},
	{regexp.MustCompile(`(?i)engagement|rehearsal`), "Engagement / Rehearsal"},
	{regexp.MustCompile(`(?i)corporate`), "Corporate Event"},
	{regexp.MustCompile(`(?i)gala`), "Gala"},
	{regexp.MustCompile(`(?i)milestone`), "Milestone Celebration"},
	{regexp.MustCompile(`(?i)anniversary`), "Anniversary"},
	{regexp.MustCompile(`(?i)birthday`), "Birthday"},
	{regexp.MustCompile(`(?i)bar.?bat|mitzvah`), "Bar / Bat Mitzvah"},
	{regexp.MustCompile(`(?i)charity`), "Charity Event"},
	{regexp.MustCompile(`(?i)graduation`), "Graduation"},
	{regexp.MustCompile(`(?i)holiday`), "Holiday Party"},
}

func occasion(eventType string) string {
	for _, o := range occasions {
		if o.re.MatchString(eventType) {
			return o.label
		}
	}
	return "Other Event"
}

func contactPreference(p string) any {
	p = strings.ToLower(schema.Trim(p))
	for _, m := range [][2]string{
		{"email", "email"}, {"phone", "cell-phone"}, {"cell", "cell-phone"}, {"text", "cell-phone"},
		{"sms", "cell-phone"}, {"home", "home-phone"}, {"work", "work-phone"},
	} {
		if strings.HasPrefix(p, m[0]) {
			return m[1]
		}
	}
	return nil
}

type person struct{ first, last string }

func split(full string) person {
	first, last, _ := strings.Cut(schema.Trim(full), " ")
	return person{first, schema.Trim(last)}
}

// same reports whether two names are one person. A missing last name matches
// any: booth visitors often give only a first name for themselves.
func (p person) same(o person) bool {
	norm := func(s string) string { return strings.ToLower(schema.Trim(s)) }
	if norm(p.first) == "" || norm(p.first) != norm(o.first) {
		return false
	}
	a, b := norm(p.last), norm(o.last)
	return a == "" || b == "" || a == b
}

// jobType picks the service line: videography first, then photo booth.
func jobType(interested []string) string {
	switch {
	case slices.Contains(interested, "visionary"):
		return "videography"
	case slices.Contains(interested, "smile"):
		return "photo-booth"
	}
	return "production"
}
