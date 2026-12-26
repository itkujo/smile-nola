package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // accepted upload format
	"os"
	"path/filepath"
	"regexp"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // accepted upload format
)

// MaxUpload is the largest thumbnail file accepted.
const MaxUpload = 5 << 20

const (
	width, height = 1280, 720
	maxPixels     = 60_000_000 // a small file can unpack to an enormous picture
)

// Thumbs keeps thumbnails beside the database, outside any build output.
type Thumbs struct{ Dir string }

var filename = regexp.MustCompile(`^\d+\.jpg$`)

// Path returns the file behind /uploads/portfolio/<name>, or "" for any other name.
func (t Thumbs) Path(name string) string {
	if !filename.MatchString(name) {
		return ""
	}
	return filepath.Join(t.Dir, name)
}

// Save crops a picture to a card and returns its address. The address changes
// with each upload, so browsers drop the old picture.
func (t Thumbs) Save(id int64, data []byte) (string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", errors.New("the file is not a readable JPEG, PNG or WebP image")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width*cfg.Height > maxPixels {
		return "", errors.New("the picture's dimensions are too large")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errors.New("the image is damaged")
	}
	src = upright(src, orientation(data))
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(out, out.Bounds(), image.NewUniform(color.Black), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(out, out.Bounds(), src, cover(src.Bounds()), draw.Over, nil)

	if err := os.MkdirAll(t.Dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(t.Dir, "upload-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	err = jpeg.Encode(tmp, out, &jpeg.Options{Quality: 85})
	if err = errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d.jpg", id)
	path := filepath.Join(t.Dir, name)
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/uploads/portfolio/%s?v=%d", name, info.ModTime().UnixMilli()), nil
}

// cover is the centred part of b with a card's proportions.
func cover(b image.Rectangle) image.Rectangle {
	w, h := b.Dx(), b.Dy()
	if w*height > h*width {
		cw := max(1, h*width/height)
		x := b.Min.X + (w-cw)/2
		return image.Rect(x, b.Min.Y, x+cw, b.Max.Y)
	}
	ch := max(1, w*height/width)
	y := b.Min.Y + (h-ch)/2
	return image.Rect(b.Min.X, y, b.Max.X, y+ch)
}

// orientation reads the EXIF orientation (1–8) phones write into JPEGs.
func orientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(data) && data[i] == 0xFF && data[i+1] != 0xDA; {
		size := int(binary.BigEndian.Uint16(data[i+2:]))
		end := min(len(data), i+2+size)
		if size < 2 {
			return 1
		}
		if seg := data[i+4 : max(i+4, end)]; data[i+1] == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			return tiffOrientation(seg[6:])
		}
		i = end
	}
	return 1
}

func tiffOrientation(t []byte) int {
	var order binary.ByteOrder = binary.LittleEndian
	if len(t) < 8 {
		return 1
	}
	if t[0] == 'M' {
		order = binary.BigEndian
	}
	at := int64(order.Uint32(t[4:]))
	if at+2 > int64(len(t)) {
		return 1
	}
	for n := int64(order.Uint16(t[at:])); n > 0; n-- {
		e := at + 2 + (n-1)*12
		if e+12 <= int64(len(t)) && order.Uint16(t[e:]) == 0x0112 {
			if o := int(order.Uint16(t[e+8:])); o >= 1 && o <= 8 {
				return o
			}
		}
	}
	return 1
}

func upright(src image.Image, o int) image.Image {
	if o == 1 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	ow, oh := w, h
	if o >= 5 {
		ow, oh = h, w
	}
	out := image.NewRGBA(image.Rect(0, 0, ow, oh))
	for y := range oh {
		for x := range ow {
			sx, sy := x, y
			switch o {
			case 2:
				sx = w - 1 - x
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sy = h - 1 - y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			out.Set(x, y, src.At(b.Min.X+sx, b.Min.Y+sy))
		}
	}
	return out
}
