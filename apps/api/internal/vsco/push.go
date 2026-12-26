package vsco

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"time"

	"github.com/itkujo/smile-nola/api/internal/store"
)

// Pusher sends rows to VSCO and logs every attempt in vsco_pushes. Its methods
// never return an error: a failed push must not affect what the visitor sees.
type Pusher struct {
	Enabled  bool
	SiteBase string
	Store    *store.Store
	Client   *Client
	Config   *Config
}

const timeout = 5 * time.Minute

// errSkip is a push that had nothing to do; its text is the logged reason.
type errSkip string

func (e errSkip) Error() string { return string(e) }

func (p *Pusher) record(log store.Push, start time.Time, note string, err error) {
	log.Verdict, log.Notes = "ok", &note
	ms := time.Since(start).Milliseconds()
	log.DurationMS = &ms
	var skip errSkip
	var refused *Error
	switch {
	case errors.As(err, &skip):
		log.Verdict, note, log.DurationMS = "skipped", string(skip), nil
	case err != nil:
		log.Verdict = "failed"
		note = err.Error()
		if r := []rune(note); len(r) > 500 {
			note = string(r[:500])
		}
		if errors.As(err, &refused) {
			status := int64(refused.Status)
			log.HTTPStatus = &status
			if refused.Body != "" {
				log.ErrorBody = &refused.Body
			}
		}
		slog.Error("VSCO push failed", "trigger", log.Trigger, "err", err)
	}
	if err := p.Store.RecordPush(log); err != nil {
		slog.Error("could not record VSCO push", "err", err)
	}
}

// ready says why an inquiry cannot be pushed, or nil.
func ready(q *store.Inquiry) error {
	switch {
	case q == nil:
		return errSkip("linked inquiry not found")
	case q.QualifiedAt == nil:
		return errSkip("inquiry not yet qualified")
	case text(q.ExternalUUID) == "":
		return errSkip("inquiry missing external_uuid")
	}
	return nil
}

// Inquiry creates the job for a qualified inquiry, or updates it if it exists.
func (p *Pusher) Inquiry(q *store.Inquiry, trigger string) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	note, err := p.pushInquiry(ctx, q)
	p.record(store.Push{Trigger: trigger, ExternalUUID: q.ExternalUUID, InquiryID: &q.ID}, start, note, err)
}

func (p *Pusher) pushInquiry(ctx context.Context, q *store.Inquiry) (string, error) {
	if !p.Enabled {
		return "", errSkip("VSCO_ENABLED is not truthy")
	}
	if err := ready(q); err != nil {
		return "", err
	}
	invite := ""
	if i, err := p.Store.ActiveInvite(q.ID); err != nil {
		slog.Warn("no builder link for VSCO", "err", err)
	} else {
		invite = p.SiteBase + "/build?invite=" + url.QueryEscape(i.Token)
	}
	ws := jobWorksheet(q, p.Config, p.SiteBase, invite)

	existing, err := p.Store.EntityID(*q.ExternalUUID, "job")
	if err != nil {
		return "", err
	}
	if existing != nil {
		return "updated job " + *existing, p.updateJob(ctx, *existing, q, ws)
	}
	var made struct {
		ID       string `json:"id"`
		Contacts []struct {
			ID      string   `json:"id"`
			Client  bool     `json:"client"`
			Roles   []string `json:"jobRoles"`
			Contact struct {
				ID   string `json:"id"`
				Kind string `json:"kind"`
			} `json:"contact"`
		} `json:"contacts"`
		Events []struct {
			ID string `json:"id"`
		} `json:"events"`
	}
	if err := p.Client.do(ctx, "POST", "/job/-/worksheet", ws, &made); err != nil {
		return "", err
	}
	if made.ID == "" {
		return "", errors.New("VSCO created a job but sent no id")
	}
	if err := p.Store.SetEntity(*q.ExternalUUID, "job", made.ID); err != nil {
		return "", err
	}
	for _, c := range made.Contacts {
		// c.ID is the job-to-contact link; orders need the contact's own id.
		id := c.Contact.ID
		if id == "" {
			id = c.ID
		}
		kind := p.contactKind(c.Roles, c.Client)
		if c.Contact.Kind == "location" {
			kind = "venue"
		} else if c.Contact.Kind != "" && c.Contact.Kind != "person" && kind != "venue" {
			continue
		}
		if err := p.setContact(*q.ExternalUUID, kind, id); err != nil {
			return "", err
		}
	}
	if len(made.Events) > 0 {
		if err := p.setContact(*q.ExternalUUID, "event-main", made.Events[0].ID); err != nil {
			return "", err
		}
	}
	return "created job " + made.ID, nil
}

func (p *Pusher) setContact(uuid, kind, id string) error {
	if kind == "" || id == "" {
		return nil
	}
	return p.Store.SetEntity(uuid, kind, id)
}

// contactKind names a contact by its roles, never by its position: VSCO
// answers with contacts in its own order.
func (p *Pusher) contactKind(roles []string, client bool) string {
	has := func(role string) bool { return slices.Contains(roles, p.Config.JobRoles[role]) }
	switch {
	case has("venue"):
		return "venue"
	case has("partner-a"):
		return "contact-partner-a"
	case has("partner-b"):
		return "contact-partner-b"
	case has("primary-contact") || client:
		return "contact-poc"
	}
	return ""
}

func (p *Pusher) updateJob(ctx context.Context, jobID string, q *store.Inquiry, ws object) error {
	path := "/job/" + url.PathEscape(jobID)
	job := object{}
	if err := p.Client.do(ctx, "GET", path, nil, &job); err != nil {
		return err
	}
	for _, k := range []string{"eventDate", "guestCount", "leadMaxBudget", "leadNotes", "jobTypeId", "leadSourceId"} {
		if ws[k] != nil {
			job[k] = ws[k]
		}
	}
	job["customFields"] = mergeFields(job["customFields"], ws["customFields"].([]object))
	if job["externalMappings"] == nil {
		job["externalMappings"] = ws["externalMappings"]
	}
	if err := p.Client.do(ctx, "PUT", path, job, nil); err != nil {
		return err
	}
	// Re-read the contacts: someone may have changed them in VSCO.
	var list struct {
		Items []struct {
			ContactID string   `json:"contactId"`
			Client    bool     `json:"client"`
			Roles     []string `json:"jobRoles"`
		} `json:"items"`
	}
	if err := p.Client.do(ctx, "GET", "/job-contact?jobId="+url.QueryEscape(jobID)+"&pageSize=50", nil, &list); err != nil {
		slog.Warn("could not refresh VSCO contacts", "err", err)
		return nil
	}
	for _, c := range list.Items {
		if err := p.setContact(*q.ExternalUUID, p.contactKind(c.Roles, c.Client), c.ContactID); err != nil {
			slog.Warn("could not record VSCO contact", "err", err)
		}
	}
	return nil
}

// mergeFields overlays our custom fields on the job's, keeping everyone else's.
func mergeFields(current any, next []object) []any {
	out, _ := current.([]any)
	out = slices.Clone(out)
	for _, n := range next {
		i := slices.IndexFunc(out, func(c any) bool {
			m, _ := c.(object)
			return m["fieldId"] == n["fieldId"]
		})
		if i >= 0 {
			out[i] = n
		} else {
			out = append(out, n)
		}
	}
	return out
}

// Submission updates the job from a builder submission and creates its order, once.
func (p *Pusher) Submission(s *store.Submission, trigger string) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	log := store.Push{Trigger: trigger, BuilderID: &s.ID, InquiryID: s.InquiryID}
	note, err := p.pushSubmission(ctx, s, &log)
	p.record(log, start, note, err)
}

func (p *Pusher) pushSubmission(ctx context.Context, s *store.Submission, log *store.Push) (string, error) {
	if !p.Enabled {
		return "", errSkip("VSCO_ENABLED is not truthy")
	}
	if s.InquiryID == nil {
		return "", errSkip("builder has no linked inquiry")
	}
	q, err := p.Store.Inquiry(*s.InquiryID)
	if err != nil {
		return "", err
	}
	if err := ready(q); err != nil {
		return "", err
	}
	uuid := *q.ExternalUUID
	log.ExternalUUID = &uuid
	ids := map[string]string{}
	for _, kind := range []string{"job", "contact-poc", "order"} {
		id, err := p.Store.EntityID(uuid, kind)
		if err != nil {
			return "", err
		}
		ids[kind] = text(id)
	}
	switch {
	case ids["job"] == "":
		return "", errSkip("no VSCO job exists for inquiry")
	case ids["contact-poc"] == "":
		return "", errSkip("no VSCO contact-poc for inquiry")
	case ids["order"] != "":
		return "", errSkip(fmt.Sprintf("order %s already exists", ids["order"]))
	}

	path := "/job/" + url.PathEscape(ids["job"])
	job := object{}
	if err := p.Client.do(ctx, "GET", path, nil, &job); err != nil {
		return "", err
	}
	patch := jobUpdate(s, p.Config, p.SiteBase)
	patch["customFields"] = mergeFields(job["customFields"], patch["customFields"].([]object))
	for k, v := range patch {
		job[k] = v
	}
	if err := p.Client.do(ctx, "PUT", path, job, nil); err != nil {
		return "", err
	}
	var made struct {
		ID string `json:"id"`
	}
	if err := p.Client.do(ctx, "POST", path+"/order", order(s, ids["contact-poc"]), &made); err != nil {
		return "", err
	}
	if made.ID == "" {
		return "", errors.New("VSCO created an order but sent no id")
	}
	return "order " + made.ID, p.Store.SetEntity(uuid, "order", made.ID)
}
