package media

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"
)

func TestParseVideoMatchesLegacy(t *testing.T) {
	b, err := os.ReadFile("../testdata/legacy.json")
	if err != nil {
		t.Fatal(err)
	}
	var l struct{ Videos [][2]json.RawMessage }
	if err := json.Unmarshal(b, &l); err != nil {
		t.Fatal(err)
	}
	for _, c := range l.Videos {
		var link string
		var want *struct{ Provider, EmbedID, WatchURL string }
		_ = json.Unmarshal(c[0], &link)
		_ = json.Unmarshal(c[1], &want)
		got := ParseVideo(link)
		if (got == nil) != (want == nil) || got != nil && *got != (Video{want.Provider, want.EmbedID, want.WatchURL}) {
			t.Errorf("%s: got %+v, want %+v", link, got, want)
		}
	}
}

// A sideways phone photo: red on top once upright (orientation 6).
func TestSaveTurnsAndCrops(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 300))
	for y := range 300 {
		for x := range 200 {
			c := color.RGBA{0, 0, 255, 255}
			if x < 100 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	exif := []byte("\xFF\xE1\x00\x22Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00")
	data := append(append([]byte{0xFF, 0xD8}, exif...), b.Bytes()[2:]...)
	if o := orientation(data); o != 6 {
		t.Fatalf("orientation = %d", o)
	}
	th := Thumbs{Dir: t.TempDir()}
	if _, err := th.Save(3, data); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(th.Path("3.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	got, err := jpeg.Decode(f)
	if err != nil || got.Bounds().Dx() != 1280 || got.Bounds().Dy() != 720 {
		t.Fatal(got.Bounds(), err)
	}
	r, _, bl, _ := got.At(640, 20).RGBA()
	r2, _, bl2, _ := got.At(640, 700).RGBA()
	if r < bl || r2 > bl2 {
		t.Error("the picture was not turned upright")
	}
}

func TestRefuses(t *testing.T) {
	th := Thumbs{Dir: t.TempDir()}
	if _, err := th.Save(1, []byte("<svg/>")); err == nil {
		t.Error("accepted a file that is not a picture")
	}
	for _, n := range []string{"../leads.db", "1.png", "a.jpg", ""} {
		if th.Path(n) != "" {
			t.Errorf("served %q", n)
		}
	}
}
