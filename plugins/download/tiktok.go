package download

import (
	"encoding/json"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"time"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("download", plugin.Meta{
		Name:        "tiktok",
		Alias:       []string{"tt", "tt3", "ttdl"},
		Description: "unduh tiktok",
		Usage:       "tiktok <url> [nocp|cp <teks>]",
		Example:     "tiktok https://vt.tiktok.com/xxxx nocp",
		Cooldown:    5,
	}, tiktokHandler)
}

const (
	tdBase    = "https://tikdownloader.io"
	tdUA      = "alfaxyz"
	maxSlides = 10
)

var (
	reURL     = regexp.MustCompile(`https?://[^\s]+`)
	reCPAfter = regexp.MustCompile(`(?is)^cp\b[ \t]*(.*)$`)
	reNoCP    = regexp.MustCompile(`(?i)\bnocp\b`)
	reH3      = regexp.MustCompile(`(?is)<h3[^>]*>(.*?)</h3>`)
	reInputID = regexp.MustCompile(`(?is)<input[^>]*id\s*=\s*"TikTokId"[^>]*>`)
	reValue   = regexp.MustCompile(`(?is)value\s*=\s*"([^"]*)"`)
	reAnchor  = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a>`)
	reHref    = regexp.MustCompile(`(?is)href\s*=\s*"([^"]*)"`)
	reSrc     = regexp.MustCompile(`(?is)src\s*=\s*"([^"]*)"`)
)

type ttResult struct {
	Kind     string // "photo" | "video"
	ID       string
	Title    string
	VideoURL string
	AudioURL string
	Images   []string
}

type ttLink struct {
	label string
	href  string
}

func tiktokHandler(c *plugin.Ctx) error {
	input := strings.TrimSpace(c.Text)
	if input == "" {
		return fmt.Errorf("pakai: %s%s <url> [nocp|cp <teks>]", c.Prefix, "tiktok")
	}

	link, mode, custom := ttParseInput(input)
	if link == "" {
		return errors.New("link TikTok nggak kedetek")
	}

	client, err := tdNewClient()
	if err != nil {
		return err
	}

	res, err := tdSearch(client, link)
	if err != nil {
		return err
	}

	caption := ""
	switch mode {
	case "nocp":
		caption = ""
	case "cp":
		caption = custom
	default:
		caption = ttDefaultCaption(res)
	}

	if res.Kind == "photo" {
		items := make([]plugin.AlbumItem, 0, len(res.Images))
		for i, src := range res.Images {
			if i >= maxSlides {
				break
			}
			data, err := ttDownload(client, src)
			if err != nil {
				continue
			}
			cap := ""
			if caption != "" {
				if i == 0 {
					cap = caption
				} else if mode == "default" {
					cap = fmt.Sprintf("Slide %d/%d", i+1, len(res.Images))
				}
			}
			items = append(items, plugin.AlbumItem{Kind: "image", Data: data, Caption: cap})
		}
		if len(items) == 0 {
			return errors.New("gagal unduh foto slide")
		}
		if err := c.S.SendAlbum(c.In.Chat, items); err != nil {
			return err
		}
	} else {
		if res.VideoURL == "" {
			return errors.New("url video nggak ketemu")
		}
		data, err := ttDownload(client, res.VideoURL)
		if err != nil {
			return err
		}
		if err := c.S.SendVideo(c.In.Chat, data, "video/mp4", caption, 0); err != nil {
			return err
		}
	}

	if res.AudioURL != "" {
		if data, err := ttDownload(client, res.AudioURL); err == nil {
			_ = c.S.SendAudio(c.In.Chat, data, "audio/mpeg")
		}
	}
	return nil
}

// ttParseInput — <url> [nocp | cp <teks>] sesuai urutan argumen bebas.
func ttParseInput(raw string) (link, mode, caption string) {
	loc := reURL.FindStringIndex(raw)
	if loc == nil {
		return "", "default", ""
	}
	link = strings.TrimRight(raw[loc[0]:loc[1]], ")].,!?;")
	before := strings.TrimSpace(raw[:loc[0]])
	after := strings.TrimSpace(raw[loc[1]:])

	if m := reCPAfter.FindStringSubmatch(after); m != nil {
		if txt := strings.TrimSpace(m[1]); txt != "" {
			return link, "cp", txt
		}
		return link, "default", ""
	}
	if m := reCPAfter.FindStringSubmatch(before); m != nil {
		if txt := strings.TrimSpace(m[1]); txt != "" {
			return link, "cp", txt
		}
		return link, "default", ""
	}
	if reNoCP.MatchString(before + " " + after) {
		return link, "nocp", ""
	}
	return link, "default", ""
}

func tdNewClient() (*http.Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &http.Client{Timeout: 90 * time.Second, Jar: jar}, nil
}

// tdSearch — warm-up /en (ambil cookie cf) lalu POST /api/ajaxSearch dan
// bedah HTML hasilnya. Nggak ada DOM parser: tiga pola regexp udah cukup buat
// markup yang selalu sama dari endpoint ini.
func tdSearch(client *http.Client, link string) (*ttResult, error) {
	warm, err := http.NewRequest(http.MethodGet, tdBase+"/en", nil)
	if err == nil {
		warm.Header.Set("User-Agent", tdUA)
		warm.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")
		if resp, werr := client.Do(warm); werr == nil {
			io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
		}
	}

	form := url.Values{"q": {link}, "lang": {"en"}}.Encode()
	req, err := http.NewRequest(http.MethodPost, tdBase+"/api/ajaxSearch", strings.NewReader(form))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", tdUA)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Origin", tdBase)
	req.Header.Set("Referer", tdBase+"/en")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tikdownloader: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return nil, errors.New("tikdownloader lagi rate-limit (429), coba lagi bentar")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("tikdownloader http %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}

	var payload struct {
		Status string `json:"status"`
		Data   string `json:"data"`
		Msg    string `json:"msg"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("balasan tikdownloader bukan json: %w", err)
	}
	if payload.Status != "ok" || payload.Data == "" {
		if payload.Msg != "" {
			return nil, errors.New(payload.Msg)
		}
		return nil, errors.New("data kosong dari tikdownloader")
	}

	return ttParse(payload.Data)
}

func ttParse(page string) (*ttResult, error) {
	res := &ttResult{Kind: "video"}

	if m := reH3.FindStringSubmatch(page); m != nil {
		res.Title = ttText(m[1])
	}
	if m := reInputID.FindString(page); m != "" {
		if v := reValue.FindStringSubmatch(m); v != nil {
			res.ID = stdhtml.UnescapeString(strings.TrimSpace(v[1]))
		}
	}

	var links []ttLink
	for _, m := range reAnchor.FindAllStringSubmatch(page, -1) {
		h := reHref.FindStringSubmatch(m[1])
		if h == nil {
			continue
		}
		href := stdhtml.UnescapeString(strings.TrimSpace(h[1]))
		if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "/") {
			continue
		}
		links = append(links, ttLink{label: ttText(m[2]), href: href})
	}

	var mp4 []ttLink
	for _, l := range links {
		if strings.Contains(strings.ToLower(l.label), "mp4") {
			mp4 = append(mp4, l)
		}
	}
	for _, l := range mp4 {
		if strings.Contains(strings.ToLower(l.label), "hd") {
			res.VideoURL = l.href
			break
		}
	}
	if res.VideoURL == "" && len(mp4) > 0 {
		res.VideoURL = mp4[0].href
	}
	for _, l := range links {
		if strings.Contains(strings.ToLower(l.label), "mp3") {
			res.AudioURL = l.href
			break
		}
	}

	// slide foto: semua blok class="download-items" di dalam .photo-list
	if i := strings.Index(page, "photo-list"); i >= 0 {
		section := page[i:]
		for _, chunk := range strings.Split(section, "download-items")[1:] {
			if len(chunk) > 4000 {
				chunk = chunk[:4000]
			}
			var src string
			if m := reHref.FindStringSubmatch(chunk); m != nil {
				src = stdhtml.UnescapeString(strings.TrimSpace(m[1]))
			}
			if src == "" || strings.HasPrefix(src, "/") || strings.HasPrefix(src, "#") {
				src = ""
				if m := reSrc.FindStringSubmatch(chunk); m != nil {
					src = stdhtml.UnescapeString(strings.TrimSpace(m[1]))
				}
			}
			if src != "" {
				res.Images = append(res.Images, src)
			}
		}
	}
	if len(res.Images) == 0 {
		for _, l := range links {
			if strings.Contains(strings.ToLower(l.label), "download image") {
				res.Images = append(res.Images, l.href)
			}
		}
	}
	if len(res.Images) > 0 {
		res.Kind = "photo"
		res.VideoURL = ""
	}

	if res.Kind == "video" && res.VideoURL == "" {
		return nil, errors.New("konten nggak ketemu / private")
	}
	if res.Kind == "photo" {
		res.Images = dedupe(res.Images)
		if len(res.Images) == 0 {
			return nil, errors.New("slide kosong")
		}
	}
	return res, nil
}

func ttDownload(client *http.Client, rawurl string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", desktopUA)
	req.Header.Set("Accept", "*/*")
	if strings.Contains(rawurl, "snapcdn.app") {
		req.Header.Set("Referer", tdBase+"/en")
	} else {
		req.Header.Set("Referer", "https://www.tiktok.com/")
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("unduh media http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxMedia+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxMedia {
		return nil, errors.New("media kegedean (>100MB)")
	}
	if len(data) == 0 {
		return nil, errors.New("media kosong")
	}
	return data, nil
}

func ttDefaultCaption(r *ttResult) string {
	title := reSpaces.ReplaceAllString(strings.TrimSpace(r.Title), " ")
	if title == "" {
		title = "-"
	}
	runes := []rune(title)
	if len(runes) > 80 {
		title = string(runes[:80]) + "..."
	}
	lines := []string{"— DOWNLOADER TIKTOK —", "", "❀ Judul : " + title}
	if r.ID != "" {
		lines = append(lines, "❀ ID : "+r.ID)
	}
	return strings.Join(lines, "\n")
}

func ttText(fragment string) string {
	plain := reTag.ReplaceAllString(fragment, " ")
	plain = stdhtml.UnescapeString(plain)
	return strings.TrimSpace(reSpaces.ReplaceAllString(plain, " "))
}

func dedupe(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}
