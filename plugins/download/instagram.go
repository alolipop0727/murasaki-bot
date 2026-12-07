package download

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"wa-go/internal/plugin"
)

// instagram — port dari botwa `plugins/download/instagramdl.js`, tapi cuma
// jalur yang nggak butuh captcha: igexport.com. Jalur fastdl/sssinstagram di
// botwa lewat Cloudflare Turnstile + signature, itu nggak masuk akal di-port.
//
// Yang didukung: post (foto/carousel) dan reel/tv. Story nggak (nggak ada di
// API ini) — balikin pesan jelas, bukan gagal tanpa sebab.
func init() {
	plugin.RegisterIn("download", plugin.Meta{
		Name:        "instagram",
		Alias:       []string{"ig", "igdl"},
		Description: "unduh instagram",
		Usage:       "instagram <url>",
		Example:     "instagram https://www.instagram.com/reel/xxx",
		Cooldown:    8,
	}, instagramHandler)
}

const igExportBase = "https://igexport.com"

var reIGLink = regexp.MustCompile(`https?://(?:www\.)?instagram\.com/(?:p|reel|reels|tv)/[A-Za-z0-9_\-.]+`)

type igItem struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

type igMedia struct {
	VideoURL string   `json:"videoUrl"`
	Items    []igItem `json:"items"`
}

type igResp struct {
	OK    bool    `json:"ok"`
	Error string  `json:"error"`
	Media igMedia `json:"media"`
}

func instagramHandler(c *plugin.Ctx) error {
	raw := strings.TrimSpace(c.Text)
	if raw == "" {
		return fmt.Errorf("pakai: %sinstagram <url>", c.Prefix)
	}
	if strings.Contains(raw, "/stories/") {
		return errors.New("story Instagram nggak didukung sumber ini (butuh login)")
	}
	link := reIGLink.FindString(raw)
	if link == "" {
		return errors.New("link post/reel Instagram nggak kedetek")
	}
	isReel := regexp.MustCompile(`/(?:reel|reels|tv)/`).MatchString(link)

	client := &http.Client{Timeout: 90 * time.Second}
	endpoint := igExportBase + "/api/ig-photo/"
	if isReel {
		endpoint = igExportBase + "/api/ig-reels/"
	}
	req, err := http.NewRequest(http.MethodGet, endpoint+"?url="+url.QueryEscape(link), nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Referer", igExportBase+"/id/video-download/")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("igexport: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("igexport http %d", resp.StatusCode)
	}

	var out igResp
	if err := json.Unmarshal(data, &out); err != nil {
		return fmt.Errorf("igexport balas bukan json: %w", err)
	}
	if !out.OK {
		return errors.New(orDefault(out.Error, "media nggak ketemu (akun private?)"))
	}

	if isReel {
		if out.Media.VideoURL == "" {
			return errors.New("video reel kosong")
		}
		vid, err := httpGet(client, out.Media.VideoURL, igExportBase+"/", desktopUA, 200<<20)
		if err != nil {
			return err
		}
		return c.S.SendVideo(c.In.Chat, vid, "video/mp4", "— INSTAGRAM REEL —", 0)
	}

	items := make([]igItem, 0, len(out.Media.Items))
	for _, it := range out.Media.Items {
		if it.URL != "" {
			items = append(items, it)
		}
	}
	if len(items) == 0 {
		return errors.New("media kosong")
	}

	if len(items) == 1 {
		it := items[0]
		media, err := httpGet(client, it.URL, igExportBase+"/", desktopUA, 200<<20)
		if err != nil {
			return err
		}
		if strings.EqualFold(it.Type, "video") {
			return c.S.SendVideo(c.In.Chat, media, "video/mp4", "— INSTAGRAM —", 0)
		}
		return c.S.SendImage(c.In.Chat, media, "", "— INSTAGRAM —")
	}

	album := make([]plugin.AlbumItem, 0, len(items))
	for i, it := range items {
		media, err := httpGet(client, it.URL, igExportBase+"/", desktopUA, 200<<20)
		if err != nil {
			continue
		}
		kind := "image"
		if strings.EqualFold(it.Type, "video") {
			kind = "video"
		}
		cap := ""
		if i == 0 {
			cap = fmt.Sprintf("— INSTAGRAM —\n%d media", len(items))
		}
		album = append(album, plugin.AlbumItem{Kind: kind, Data: media, Caption: cap})
	}
	if len(album) == 0 {
		return errors.New("semua media gagal diunduh")
	}
	return c.S.SendAlbum(c.In.Chat, album)
}
