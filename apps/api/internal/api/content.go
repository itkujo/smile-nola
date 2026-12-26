package api

import (
	"encoding/json"
	"log/slog"
	"strings"

	"github.com/itkujo/smile-nola/api/internal/media"
	"github.com/itkujo/smile-nola/api/internal/schema"
	"github.com/itkujo/smile-nola/api/internal/store"
)

func (s *Server) contentOps() map[string]operation {
	collections := func(v any) (any, *schema.Issue) {
		if _, list := v.([]any); !list && !schema.IsUndefined(v) {
			v = []any{v} // a form with one box ticked sends one value
		}
		return schema.Array(schema.Enum(store.CollectionIDs), 1, "Pick at least one collection")(v)
	}
	order := schema.Num(schema.Number{Coerce: true, Int: true})
	texts := []schema.Field{
		field("url", schema.Opt(schema.Str(schema.Trimmed, schema.Max(500)))),
		field("gallery_url", schema.Opt(schema.Str(schema.Trimmed, schema.Max(500)))),
		field("case_study_url", schema.Opt(schema.Str(schema.Trimmed, schema.Max(500)))),
		field("description", schema.Opt(schema.Str(schema.Trimmed, schema.Max(2000)))),
	}
	create := func(fields ...schema.Field) schema.Schema {
		return object(append(fields, field("featured", schema.Default(schema.Truthy, false)), field("display_order", schema.Default(order, int64(0))))...)
	}
	change := func(fields ...schema.Field) schema.Schema {
		return object(append(append([]schema.Field{field("id", schema.ID())}, fields...),
			field("featured", schema.Opt(schema.Truthy)), field("display_order", schema.Opt(order)))...)
	}
	return map[string]operation{
		"portfolio_list": {object(field("collection", schema.Opt(schema.Str()))), func(c *call) (any, error) {
			id := c.in.Str("collection")
			if !contains(store.CollectionIDs, id) {
				id = ""
			}
			rows, err := s.Store.Portfolio(id)
			return map[string]any{"items": rows}, err
		}},
		"portfolio_get": {byID, func(c *call) (any, error) { return s.portfolioItem(c) }},
		"portfolio_create": {create(append([]schema.Field{field("collections", collections),
			field("title", schema.Str(schema.Trimmed, schema.Min(1, "Title is required"), schema.Max(200)))}, texts...)...), s.createPortfolio},
		"portfolio_update": {change(append([]schema.Field{field("collections", schema.Opt(collections)),
			field("title", schema.Opt(schema.Str(schema.Trimmed, schema.Min(1), schema.Max(200))))}, texts...)...), s.updatePortfolio},
		"portfolio_delete": {byID, func(c *call) (any, error) {
			return gone(s.Store.DeletePortfolio(c.in.Int("id")))("Item not found.")
		}},

		"testimonials_list": {object(
			field("featured", schema.Opt(schema.Enum([]string{"true", "false"}))),
			field("limit", schema.Opt(schema.Num(schema.Number{Coerce: true, Int: true, Min: schema.F(1), Max: schema.F(200)}))),
		), func(c *call) (any, error) {
			rows, err := s.Store.Testimonials(c.in.Str("featured") == "true", c.in.Int("limit"))
			return map[string]any{"items": rows}, err
		}},
		"testimonials_get": {byID, func(c *call) (any, error) { return s.testimonial(c) }},
		"testimonials_create": {create(
			field("quote", schema.Str(schema.Trimmed, schema.Min(1, "Quote is required"), schema.Max(4000))),
			field("attribution", schema.Str(schema.Trimmed, schema.Min(1, "Attribution is required"), schema.Max(200))),
		), func(c *call) (any, error) {
			id, err := s.Store.InsertTestimonial(changes(c.in))
			if err != nil {
				return nil, err
			}
			item, err := s.Store.Testimonial(id)
			return map[string]any{"ok": true, "id": id, "item": item}, err
		}},
		"testimonials_update": {change(
			field("quote", schema.Opt(schema.Str(schema.Trimmed, schema.Min(1), schema.Max(4000)))),
			field("attribution", schema.Opt(schema.Str(schema.Trimmed, schema.Min(1), schema.Max(200)))),
		), func(c *call) (any, error) {
			if _, err := s.testimonial(c); err != nil {
				return nil, err
			}
			set := changes(c.in)
			if len(set) == 0 {
				return nil, badRequest("body: Nothing to update")
			}
			if err := s.Store.UpdateTestimonial(c.in.Int("id"), set); err != nil {
				return nil, err
			}
			item, err := s.testimonial(c)
			return map[string]any{"ok": true, "item": item}, err
		}},
		"testimonials_delete": {byID, func(c *call) (any, error) {
			return gone(s.Store.DeleteTestimonial(c.in.Int("id")))("Testimonial not found.")
		}},

		"settings_banner_get": {nothing, func(*call) (any, error) { return s.banner(), nil }},
		"settings_banner_put": {bannerInput, s.putBanner},
	}
}

func gone(deleted bool, err error) func(string) (any, error) {
	return func(missing string) (any, error) {
		if err == nil && !deleted {
			return nil, notFound("%s", missing)
		}
		return ok{true}, err
	}
}

// changes turns checked input into columns to write.
func changes(in schema.Values) store.Changes {
	out := store.Changes{}
	for k, v := range in {
		switch t := v.(type) {
		case bool:
			out[k] = 0
			if t {
				out[k] = 1
			}
		case []any:
			out[k] = in.Strings(k)
		default:
			out[k] = v
		}
	}
	delete(out, "id")
	return out
}

func (s *Server) testimonial(c *call) (*store.Testimonial, error) {
	t, err := s.Store.Testimonial(c.in.Int("id"))
	if err == nil && t == nil {
		return nil, notFound("Testimonial not found.")
	}
	return t, err
}

func (s *Server) portfolioItem(c *call) (*store.PortfolioItem, error) {
	p, err := s.Store.PortfolioItem(c.in.Int("id"))
	if err == nil && p == nil {
		return nil, notFound("Item not found.")
	}
	return p, err
}

func checkFile(f *upload) error {
	if f == nil {
		return nil
	}
	if len(f.data) > media.MaxUpload {
		return badRequest("thumbnail: Thumbnail too large (max 5 MB)")
	}
	if !contains([]string{"image/jpeg", "image/jpg", "image/png", "image/webp"}, f.contentType) {
		kind := f.contentType
		if kind == "" {
			kind = "unknown"
		}
		return badRequest("thumbnail: Thumbnail must be JPEG, PNG, or WebP (got %s)", kind)
	}
	return nil
}

// portfolioChanges works out the columns, including what a video link implies.
func (s *Server) portfolioChanges(c *call) (store.Changes, error) {
	set := changes(c.in)
	for _, k := range []string{"url", "gallery_url", "case_study_url", "description"} {
		if set[k] == "" {
			set[k] = nil
		}
	}
	link, sent := set["url"]
	if !sent {
		return set, checkFile(c.file)
	}
	set["embed_id"], set["provider"] = nil, nil
	if link != nil {
		v := media.ParseVideo(link.(string))
		if v == nil {
			return nil, badRequest("url: URL must be a YouTube, Vimeo, or PicTime gallery link")
		}
		set["embed_id"], set["provider"] = v.ID, v.Provider
		if c.file == nil {
			set["thumbnail_url"] = nil
			if t := media.Thumbnail(c.r.Context(), s.HTTP, v); t != "" {
				set["thumbnail_url"] = t
			}
		}
	}
	return set, checkFile(c.file)
}

// saveThumbnail stores an uploaded picture and answers with the item. The item
// is already saved, so a bad picture is a warning and not a failure.
func (s *Server) saveThumbnail(c *call, id int64, verb string) (any, error) {
	out := map[string]any{"ok": true, "id": id}
	if c.file != nil {
		link, err := s.Thumbs.Save(id, c.file.data)
		if err == nil {
			err = s.Store.UpdatePortfolio(id, store.Changes{"thumbnail_url": link})
		}
		if err != nil {
			out["warning"] = "Item " + verb + " but thumbnail upload failed: " + err.Error()
		}
	}
	item, err := s.Store.PortfolioItem(id)
	out["item"] = item
	return out, err
}

func (s *Server) createPortfolio(c *call) (any, error) {
	if c.in.Str("url") == "" && c.file == nil {
		return nil, badRequest("url: Provide a video URL OR upload a custom thumbnail — photo-only items still need a thumbnail.")
	}
	set, err := s.portfolioChanges(c)
	if err != nil {
		return nil, err
	}
	id, err := s.Store.InsertPortfolio(set)
	if err != nil {
		return nil, err
	}
	return s.saveThumbnail(c, id, "saved")
}

func (s *Server) updatePortfolio(c *call) (any, error) {
	have, err := s.portfolioItem(c)
	if err != nil {
		return nil, err
	}
	set, err := s.portfolioChanges(c)
	if err != nil {
		return nil, err
	}
	after := func(column string, now *string) bool {
		if v, sent := set[column]; sent {
			return v != nil
		}
		return str(now) != ""
	}
	if !after("url", have.URL) && !after("thumbnail_url", have.ThumbnailURL) && c.file == nil {
		return nil, badRequest("url: Item must keep either a video URL or a thumbnail. Upload a thumbnail before clearing the URL.")
	}
	if len(set) == 0 && c.file == nil {
		return nil, badRequest("body: Nothing to update")
	}
	if len(set) > 0 {
		if err := s.Store.UpdatePortfolio(have.ID, set); err != nil {
			return nil, err
		}
	}
	return s.saveThumbnail(c, have.ID, "updated")
}

/* ---- The announcement banner ---- */

// Banner is the line above the site's header.
type Banner struct {
	Enabled   bool    `json:"enabled"`
	Message   string  `json:"message"`
	LinkURL   *string `json:"linkUrl"`
	LinkLabel *string `json:"linkLabel"`
	Variant   string  `json:"variant"`
}

var bannerInput = object(
	field("enabled", schema.Bool),
	field("message", schema.Str(schema.Trimmed, schema.Max(240))),
	field("linkUrl", nullable(schema.Str(schema.Trimmed, schema.Max(500), schema.Check(func(v string) bool {
		for _, p := range []string{"/", "http://", "https://", "mailto:", "tel:"} {
			if strings.HasPrefix(v, p) {
				return true
			}
		}
		return v == ""
	}, func(string) string { return "linkUrl must be root-relative or absolute http(s)/mailto/tel" })))),
	field("linkLabel", nullable(schema.Str(schema.Trimmed, schema.Max(40)))),
	field("variant", schema.Enum([]string{"gold", "champagne", "coral"})),
)

func nullable(s schema.Schema) schema.Schema {
	return func(v any) (any, *schema.Issue) {
		if v == nil {
			return nil, nil
		}
		return s(v)
	}
}

func toBanner(v schema.Values) Banner {
	return Banner{v.Bool("enabled"), v.Str("message"), v.StrPtr("linkUrl"), v.StrPtr("linkLabel"), v.Str("variant")}
}

// banner reads the saved banner. Anything unreadable shows no banner rather than break the site.
func (s *Server) banner() Banner {
	off := Banner{Variant: "gold"}
	raw, err := s.Store.Setting("banner")
	if err != nil {
		slog.Error("could not read the banner", "err", err)
	}
	if err != nil || raw == "" {
		return off
	}
	var saved any
	if json.Unmarshal([]byte(raw), &saved) != nil {
		return off
	}
	v, issue := bannerInput(saved)
	if issue != nil {
		slog.Warn("the saved banner is not valid", "issue", issue.Message("banner"))
		return off
	}
	return toBanner(v.(schema.Values))
}

func (s *Server) putBanner(c *call) (any, error) {
	b := toBanner(c.in)
	if str(b.LinkURL) == "" || str(b.LinkLabel) == "" { // a link needs both
		b.LinkURL, b.LinkLabel = nil, nil
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	if err := s.Store.SetSetting("banner", string(raw)); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "banner": s.banner()}, nil
}
