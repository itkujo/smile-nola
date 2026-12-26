package showcase

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"
)

func get(target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
	return w
}

func TestHandler(t *testing.T) {
	for target, want := range map[string]int{
		"/showcase/lindsey-daniel/":                                          200,
		"/showcase/lindsey-daniel/about/":                                    200,
		"/showcase/lindsey-daniel/gallery/":                                  200,
		"/showcase/lindsey-daniel/rsvp/":                                     200,
		"/showcase/lindsey-daniel/wp-includes/js/jquery/jquery.min.js?ver=3": 200,
		"/showcase/lindsey-daniel":                                           301,
		"/showcase/lindsey-daniel/about":                                     301,
		"/showcase/":                                                         404, // no listings
		"/showcase/lindsey-daniel/wp-content/":                               404,
		"/showcase/lindsey-daniel/nope.css":                                  404,
		"/showcase/nobody/":                                                  404,
		"/showcase/../showcase.go":                                           404,
		"/showcase/lindsey-daniel/../../showcase.go":                         404,
		"/showcase/%2e%2e/showcase.go":                                       404,
		"/showcase/lindsey-daniel/..%2f..%2fshowcase.go":                     404,
		`/showcase/lindsey-daniel/..%5c..%5cshowcase.go`:                     404,
	} {
		if got := get(target).Code; got != want {
			t.Errorf("%s: status %d, want %d", target, got, want)
		}
	}
	// Relative, so it holds behind the public site.
	if to := get("/showcase/lindsey-daniel/about").Header().Get("Location"); to != "about/" {
		t.Error("redirected to", to)
	}
	home := get("/showcase/lindsey-daniel/")
	if kind := home.Header().Get("Content-Type"); !strings.HasPrefix(kind, "text/html") {
		t.Error("home is", kind)
	}
	if !strings.Contains(home.Body.String(), "We Are Getting Married") {
		t.Error("not the home page")
	}
}

// Every file a saved page names must be there, under the site's own path.
func TestSavedPagesAreWhole(t *testing.T) {
	named := regexp.MustCompile(`(?:(?:href|src|action|data-mfp-src)=["']|srcset="|\d+w, |url\(["']?)(/[^"')\s]*)`)
	pages := 0
	err := fs.WalkDir(embedded, "sites", func(file string, d fs.DirEntry, err error) error {
		if err != nil || path.Ext(file) != ".html" {
			return err
		}
		pages++
		b, err := fs.ReadFile(embedded, file)
		if err != nil {
			return err
		}
		page, site := string(b), Prefix+"/"+strings.Split(file, "/")[1]+"/"
		if !strings.Contains(page, `<meta name="robots" content="noindex">`) {
			t.Errorf("%s may be indexed", file)
		}
		if strings.Contains(page, "thevelez.family") {
			t.Errorf("%s names the old domain", file)
		}
		for _, m := range named.FindAllStringSubmatch(page, -1) {
			if !strings.HasPrefix(m[1], site) {
				t.Errorf("%s leaves the site: %s", file, m[1])
			} else if code := get(m[1]).Code; code != 200 {
				t.Errorf("%s: %s is %d", file, m[1], code)
			}
		}
		return nil
	})
	if err != nil || pages != 4 {
		t.Fatal(pages, "pages", err)
	}
}

func TestGalleryIsASample(t *testing.T) {
	page := get("/showcase/lindsey-daniel/gallery/").Body.String()
	if strings.Contains(page, "el_masonry_gallery_pagination_wrapper\"") {
		t.Error("the pager is still there, with no WordPress to answer it")
	}
	photos := map[string]bool{}
	for _, m := range regexp.MustCompile(`data-mfp-src="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		photos[m[1]] = true
		if kind := get(m[1]).Header().Get("Content-Type"); kind != "image/jpeg" {
			t.Errorf("%s is %s", m[1], kind)
		}
	}
	if len(photos) != 20 {
		t.Errorf("%d photos, want 20", len(photos))
	}
}

func TestRSVPButtonOpensThePage(t *testing.T) {
	home := get("/showcase/lindsey-daniel/").Body.String()
	if !strings.Contains(home, `dipl_modal_trigger_button" href="/showcase/lindsey-daniel/rsvp/">RSVP HERE</a>`) {
		t.Error("RSVP HERE does not link to the RSVP page")
	}
}
