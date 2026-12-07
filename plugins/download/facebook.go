package download

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"wa-go/internal/plugin"
)

// facebook — port dari botwa `plugins/download/facebookdl.js`. Sumbernya
// api.azbry.com yang balikin JSON berisi daftar media per kualitas (hd/sd).
func init() {
	plugin.RegisterIn("download", plugin.Meta{
		Name:        "facebook",
		Alias:       []string{"fb", "fbdl"},
		Description: "unduh facebook",
		Usage:       "facebook <url>",
		Example:     "facebook https://www.facebook.com/watch?v=123",
		Cooldown:    8,
	}, facebookHandler)
}

const fbAPI = "https://api.azbry.com/api/download/facebook?url="

type fbMedia struct {
	Quality       string `json:"quality"`
	URL           string `json:"url"`
	FormattedSize string `json:"formattedSize"`
}

type fbResp struct {
	Status  bool    `json:"status"`
	Message string  `json:"message"`
	Result  *fbData `json:"result"`
}

type fbData struct {
	Title  string    `json:"title"`
	Medias []fbMedia `json:"medias"`
}

func facebookHandler(c *plugin.Ctx) error {
	link := strings.TrimSpace(c.Text)
	if link == "" {
		return fmt.Errorf("pakai: %sfacebook <url>", c.Prefix)
	}
	if !strings.Contains(link, "facebook.com") && !strings.Contains(link, "fb.watch") && !strings.Contains(link, "fb.com") {
		return errors.New("itu bukan link Facebook")
	}

	client := &http.Client{Timeout: 90 * time.Second}
	req, err := http.NewRequest(http.MethodGet, fbAPI+url.QueryEscape(link), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", desktopUA)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("azbry: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("azbry http %d", resp.StatusCode)
	}

	var out fbResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return fmt.Errorf("azbry balas bukan json: %w", err)
	}
	if !out.Status || out.Result == nil || len(out.Result.Medias) == 0 {
		msg := out.Message
		if msg == "" {
			msg = "media nggak ketemu (post private / cuma foto)"
		}
		return errors.New(msg)
	}

	video := pickFbMedia(out.Result.Medias)
	if video.URL == "" {
		return errors.New("url video kosong")
	}
	data, err := httpGet(client, video.URL, "https://www.facebook.com/", desktopUA, 200<<20)
	if err != nil {
		return err
	}

	quality := strings.ToUpper(video.Quality)
	if quality == "" {
		quality = "NORMAL"
	}
	caption := fmt.Sprintf("— FACEBOOK —\n\n❀ Judul : %s\n❀ Kualitas : %s", clip(orDefault(out.Result.Title, "Video Facebook"), 90), quality)
	if video.FormattedSize != "" {
		caption += "\n❀ Ukuran : " + video.FormattedSize
	}
	return c.S.SendVideo(c.In.Chat, data, "video/mp4", caption, 0)
}

// pickFbMedia — hd dulu, lalu sd, lalu apa pun yang ada url-nya.
func pickFbMedia(list []fbMedia) fbMedia {
	for _, want := range []string{"hd", "sd"} {
		for _, m := range list {
			if strings.EqualFold(m.Quality, want) && m.URL != "" {
				return m
			}
		}
	}
	for _, m := range list {
		if m.URL != "" {
			return m
		}
	}
	return fbMedia{}
}
