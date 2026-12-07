package media

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"

	"wa-go/internal/plugin"
)

// vo — kirim media sebagai "sekali lihat" (view once): client cuma bisa buka
// sekali, sisanya hilang. Tanpa argumen = gambar tes sintetis, dengan URL =
// ambil media dari URL itu (foto mp4/webp juga jalan, mime dideteksi).
func init() {
	plugin.RegisterIn("media", plugin.Meta{
		Name:        "vo",
		Alias:       []string{"viewonce", "sekali"},
		Description: "media sekali lihat",
		Usage:       "vo [url]",
		Example:     "vo https://contoh.com/foto.jpg",
	}, viewOnceHandler)
}

func viewOnceHandler(c *plugin.Ctx) error {
	url := strings.TrimSpace(c.Text)
	if url == "" {
		data, err := gradientPNG(720, 1280)
		if err != nil {
			return err
		}
		return c.S.SendViewOnce(c.In.Chat, data, "image/png", "sekali lihat · gambar tes", false)
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return errors.New("argumen harus URL http(s), atau kosongin buat gambar tes")
	}
	data, err := c.S.Fetch(url)
	if err != nil {
		return err
	}
	mime := http.DetectContentType(data)
	video := strings.HasPrefix(mime, "video/")
	return c.S.SendViewOnce(c.In.Chat, data, mime, "", video)
}

// gradientPNG — gambar uji, cukup buat mastiin bubble view-once
// kebentuk tanpa perlu aset di host.
func gradientPNG(w, h int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := uint8(20 + (200*x)/w)
			g := uint8(30 + (170*y)/h)
			b := uint8(200 - (150*x)/w)
			img.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
