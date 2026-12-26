// Package notify writes what leaves the site for people and other tools: the
// notification emails and the CSV export. Zapier and HoneyBook read these, so
// subjects, labels and column names must not change.
package notify

import (
	"fmt"
	"strings"

	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func trimmed(p *string) string { return schema.Trim(str(p)) }

func firstOf(options ...string) string {
	for _, o := range options {
		if o != "" {
			return o
		}
	}
	return ""
}

func contactName(first, last string) string {
	return firstOf(schema.Trim(strings.TrimPrefix(first+" "+last, " ")), "(unknown)")
}

func inquiryNames(q *store.Inquiry) string {
	p1, p2 := trimmed(q.Partner1Name), trimmed(q.Partner2Name)
	switch {
	case p1 != "" && p2 != "":
		return p1 + " & " + p2
	case p1 != "":
		return p1
	}
	return contactName(q.FirstName, q.LastName)
}

func projectType(t *string) string {
	s := trimmed(t)
	if s == "" {
		return "Event"
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

func date(d *string) string { return firstOf(trimmed(d), "TBD") }

func inquiryTitle(q *store.Inquiry) string {
	return projectType(q.EventType) + " · " + inquiryNames(q) + " · " + date(q.EventDate)
}

func builderTitle(s *store.Submission, linked *store.Inquiry) string {
	names := contactName(s.FirstName, s.LastName)
	if linked != nil {
		names = inquiryNames(linked)
	}
	return projectType(s.EventType) + " Build · " + names + " · " + date(s.EventDate)
}

// ProjectName is the name an inquiry gets in HoneyBook.
func ProjectName(q *store.Inquiry) string { return fmt.Sprintf("%s #%d", inquiryTitle(q), q.ID) }
