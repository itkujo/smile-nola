// Package media understands portfolio videos and stores their thumbnails.
package media

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/itkujo/smile-nola/api/internal/schema"
)

// Video is a recognised video link.
type Video struct{ Provider, ID, WatchURL string }

var (
	youtubePath = regexp.MustCompile(`^/(?:embed|v|shorts)/([A-Za-z0-9_-]+)`)
	number      = regexp.MustCompile(`^\d+$`)
)

// ParseVideo recognises YouTube, Vimeo and PicTime links; anything else is nil.
func ParseVideo(link string) *Video {
	u, err := url.Parse(schema.Trim(link))
	if err != nil || u.Host == "" {
		return nil
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	parts := strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	youtube := func(id string) *Video {
		if id == "" {
			return nil
		}
		return &Video{"youtube", id, "https://www.youtube.com/watch?v=" + id}
	}
	switch {
	case host == "youtu.be" && len(parts) > 0:
		return youtube(parts[0])
	case host == "youtube.com" || host == "m.youtube.com" || host == "music.youtube.com":
		if u.Path == "/watch" {
			return youtube(u.Query().Get("v"))
		}
		if m := youtubePath.FindStringSubmatch(u.Path); m != nil {
			return youtube(m[1])
		}
	case host == "vimeo.com" || host == "player.vimeo.com":
		// The id is last, except when a private link adds a hash after it.
		if n := len(parts); n > 0 && number.MatchString(parts[n-1]) {
			return vimeo(parts[n-1])
		}
		for _, p := range parts {
			if number.MatchString(p) {
				return vimeo(p)
			}
		}
	case host == "pic-time.com" || strings.HasSuffix(host, ".pic-time.com"):
		for i, p := range parts {
			if p == "featuredvideo" && i+1 < len(parts) && number.MatchString(parts[i+1]) {
				return &Video{"pictime", parts[i+1], u.Scheme + "://" + u.Host + "/" + strings.Join(parts[:i], "/")}
			}
		}
	}
	return nil
}

func vimeo(id string) *Video { return &Video{"vimeo", id, "https://vimeo.com/" + id} }

// Thumbnail finds the provider's own thumbnail, or "" when there is none.
func Thumbnail(ctx context.Context, client *http.Client, v *Video) string {
	switch v.Provider {
	case "youtube":
		return "https://img.youtube.com/vi/" + v.ID + "/hqdefault.jpg"
	case "vimeo":
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://vimeo.com/api/oembed.json?url="+url.QueryEscape(v.WatchURL), nil)
		if err != nil {
			return ""
		}
		res, err := client.Do(req)
		if err != nil {
			return ""
		}
		defer res.Body.Close()
		var got struct {
			URL string `json:"thumbnail_url"`
		}
		if res.StatusCode != http.StatusOK || json.NewDecoder(res.Body).Decode(&got) != nil {
			return ""
		}
		return got.URL
	}
	return ""
}
