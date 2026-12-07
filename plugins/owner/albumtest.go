package owner

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"wa-go/internal/plugin"
)

// albumtest — diagnostik: kirim 3 gambar sintetis sebagai SATU album biar
// kebukti protokol AlbumMessage + MEDIA_ALBUM nyambung di client.
func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "albumtest",
		Description: "tes album",
		Usage:       "albumtest",
		OwnerOnly:   true,
	}, albumTestHandler)
}

func albumTestHandler(c *plugin.Ctx) error {
	colors := []color.RGBA{{220, 60, 60, 255}, {60, 180, 90, 255}, {60, 110, 220, 255}}
	items := make([]plugin.AlbumItem, 0, len(colors))
	for i, col := range colors {
		data, err := solidPNG(col, 480, 480)
		if err != nil {
			return err
		}
		items = append(items, plugin.AlbumItem{
			Kind:    "image",
			Data:    data,
			Mime:    "image/png",
			Caption: fmt.Sprintf("album #%d", i+1),
		})
	}
	return c.S.SendAlbum(c.In.Chat, items)
}

func solidPNG(col color.RGBA, w, h int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, col)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
