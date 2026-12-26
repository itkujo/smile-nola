package notify

import (
	"strconv"
	"strings"

	"github.com/itkujo/smile-nola/api/internal/jsonx"
	"github.com/itkujo/smile-nola/api/internal/store"
)

type column struct {
	header string
	value  func(*store.Inquiry) string
}

func text(get func(*store.Inquiry) *string) func(*store.Inquiry) string {
	return func(q *store.Inquiry) string { return str(get(q)) }
}

// The first columns are HoneyBook's own names; it ignores the rest.
var columns = []column{
	{"First Name", func(q *store.Inquiry) string { return q.FirstName }},
	{"Last Name", func(q *store.Inquiry) string { return q.LastName }},
	{"Email", func(q *store.Inquiry) string { return q.Email }},
	{"Phone", func(q *store.Inquiry) string { return q.Phone }},
	{"Project Name", ProjectName},
	{"Project ID", func(q *store.Inquiry) string { return strconv.FormatInt(q.ID, 10) }},
	{"Event Date", text(func(q *store.Inquiry) *string { return q.EventDate })},
	{"Event Type", text(func(q *store.Inquiry) *string { return q.EventType })},
	{"Venue", text(func(q *store.Inquiry) *string { return q.Venue })},
	{"Notes", text(func(q *store.Inquiry) *string { return q.Message })},
	{"Partner 1", text(func(q *store.Inquiry) *string { return q.Partner1Name })},
	{"Partner 2", text(func(q *store.Inquiry) *string { return q.Partner2Name })},
	{"Event Setting", text(func(q *store.Inquiry) *string { return q.EventSetting })},
	{"POC Relationship", text(func(q *store.Inquiry) *string { return q.POCRelationship })},
	{"Source", func(q *store.Inquiry) string { return q.Source }},
	{"Status", func(q *store.Inquiry) string { return q.Status }},
	{"Preferred Contact", text(func(q *store.Inquiry) *string { return q.PreferredContact })},
	{"Guest Count", func(q *store.Inquiry) string {
		if q.GuestCount == nil {
			return ""
		}
		return strconv.FormatInt(*q.GuestCount, 10)
	}},
	{"Event Start", text(func(q *store.Inquiry) *string { return q.EventStart })},
	{"Event End", text(func(q *store.Inquiry) *string { return q.EventEnd })},
	{"Planner", text(func(q *store.Inquiry) *string { return q.Planner })},
	{"Budget Range", text(func(q *store.Inquiry) *string { return q.BudgetRange })},
	{"Collections Interested", func(q *store.Inquiry) string {
		if _, ok := jsonx.Array([]byte(str(q.CollectionsInterested))); !ok {
			return ""
		}
		return jsonx.Text([]byte(*q.CollectionsInterested), ", ")
	}},
	{"Collection Detail", collectionDetail},
	{"Referral", text(func(q *store.Inquiry) *string { return q.Referral })},
	{"Admin Notes", text(func(q *store.Inquiry) *string { return q.Notes })},
	{"External UUID", text(func(q *store.Inquiry) *string { return q.ExternalUUID })},
	{"Captured At", func(q *store.Inquiry) string { return q.CreatedAt }},
	{"Inquiry ID", func(q *store.Inquiry) string { return strconv.FormatInt(q.ID, 10) }},
}

func collectionDetail(q *store.Inquiry) string {
	groups, _ := jsonx.Object([]byte(str(q.CollectionFieldsJSON)))
	out := []string{}
	for _, g := range groups {
		fields, _ := jsonx.Object(g.Value)
		inner := []string{}
		for _, f := range fields {
			if !jsonx.Blank(f.Value) {
				inner = append(inner, f.Key+": "+jsonx.Text(f.Value, ","))
			}
		}
		if len(inner) > 0 {
			out = append(out, "["+g.Key+"] "+strings.Join(inner, "; "))
		}
	}
	return strings.Join(out, " | ")
}

func cell(s string) string {
	if strings.ContainsAny(s, "\",\r\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

// CSV renders inquiries as a HoneyBook-importable file, with the byte-order
// mark Excel needs to read accents.
func CSV(rows []store.Inquiry) string {
	var b strings.Builder
	b.WriteString("\uFEFF")
	line := func(value func(column) string) {
		for i, c := range columns {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(cell(value(c)))
		}
		b.WriteString("\r\n")
	}
	line(func(c column) string { return c.header })
	for i := range rows {
		line(func(c column) string { return c.value(&rows[i]) })
	}
	return b.String()
}
