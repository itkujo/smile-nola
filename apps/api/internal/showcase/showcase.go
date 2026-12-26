// Package showcase serves saved copies of websites Smile NOLA has designed.
//
// Each directory in sites is one static website, shown at /showcase/<name>/.
// Its pages must name their own files by that full path.
//
// lindsey-daniel was saved from the WordPress site at thevelez.family. Beyond
// the new paths, the copy differs from the capture only where WordPress is
// missed: links to its feeds and API are gone, and pictures saved in fewer
// sizes list only those. The gallery is a sample: 20 of its 247 photos, at up to
// 2000 pixels, without the pager that asked WordPress for the rest.
// Two links are mended: the logo, which had pointed at the theme's demo, goes
// home, and "RSVP HERE", which had opened an empty overlay, goes to rsvp/.
package showcase

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// Prefix is where the sites are served.
const Prefix = "/showcase"

//go:embed sites
var embedded embed.FS

// Handler serves the saved sites. A directory answers with its index.html and
// is never listed.
func Handler() http.Handler {
	sites, err := fs.Sub(embedded, "sites")
	if err != nil {
		panic(err)
	}
	files := http.FileServerFS(sites)
	return http.StripPrefix(Prefix, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.Trim(r.URL.Path, "/")
		info, err := fs.Stat(sites, name) // refuses any name with ".." in it
		if err == nil && info.IsDir() {
			_, err = fs.Stat(sites, path.Join(name, "index.html"))
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=86400")
		files.ServeHTTP(w, r)
	}))
}
