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

// twitter — port dari botwa `plugins/download/twitter.js`. Alurnya: kirim link
// ke savetwitter.net, dia balik HTML berisi link MP4 per kualitas di
// dl.snapcdn.app. HTML-nya selalu bentuk yang sama, regexp udah cukup.
func init() {
	plugin.RegisterIn("download", plugin.Meta{
		Name:        "twitter",
		Alias:       []string{"tw", "twdl", "xdl"},
		Description: "unduh twitter/x",
		Usage:       "twitter <url>",
		Example:     "twitter https://x.com/user/status/123",
		Cooldown:    8,
	}, twitterHandler)
}

const stwBase = "https://savetwitter.net"

var (
	reTwH3     = regexp.MustCompile(`(?is)<h3[^>]*>(.*?)</h3>`)
	reTwDur    = regexp.MustCompile(`(?is)<p[^>]*>\s*(\d+:\d+)\s*</p>`)
	reTwThumb  = regexp.MustCompile(`(?is)<img[^>]+src\s*=\s*"([^"]+)"`)
	reTwMp4    = regexp.MustCompile(`(?is)href\s*=\s*"(https://dl\.snapcdn\.app/get\?token=[^"]+)"[^>]*>.*?MP4\s*\(([^)]+)\)`)
	reTwAnyMp4 = regexp.MustCompile(`(?is)href\s*=\s*"(https://dl\.snapcdn\.app/get\?token=[^"]+)"`)
)

func twitterHandler(c *plugin.Ctx) error {
	link := strings.TrimSpace(c.Text)
	if link == "" {
		return fmt.Errorf("pakai: %stwitter <url>", c.Prefix)
	}
	if !strings.Contains(link, "twitter.com") && !strings.Contains(link, "x.com") {
		return errors.New("itu bukan link X/Twitter")
	}

	client := &http.Client{Timeout: 90 * time.Second}
	html, err := stwSearch(client, link)
	if err != nil {
		return err
	}

	title := "Twitter Video"
	if m := reTwH3.FindStringSubmatch(html); m != nil {
		title = plainText(m[1])
	}
	duration := "-"
	if m := reTwDur.FindStringSubmatch(html); m != nil {
		duration = m[1]
	}

	type mp4 struct{ url, quality string }
	var list []mp4
	for _, m := range reTwMp4.FindAllStringSubmatch(html, -1) {
		list = append(list, mp4{url: m[1], quality: strings.TrimSpace(m[2])})
	}
	if len(list) == 0 {
		for _, m := range reTwAnyMp4.FindAllStringSubmatch(html, -1) {
			list = append(list, mp4{url: m[1], quality: "?"})
		}
	}
	if len(list) == 0 {
		return errors.New("video nggak ketemu (post private/dihapus?)")
	}
	best := list[0]

	data, err := httpGet(client, best.url, stwBase+"/", desktopUA, 200<<20)
	if err != nil {
		return err
	}
	caption := fmt.Sprintf("— TWITTER —\n\n❀ Judul : %s\n❀ Durasi : %s\n❀ Kualitas : %s", clip(title, 90), duration, best.quality)
	return c.S.SendVideo(c.In.Chat, data, "video/mp4", caption, 0)
}

func stwSearch(client *http.Client, link string) (string, error) {
	form := url.Values{"q": {link}, "lang": {"id"}, "cftoken": {""}}.Encode()
	req, err := http.NewRequest(http.MethodPost, stwBase+"/api/ajaxSearch", strings.NewReader(form))
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Origin", stwBase)
	req.Header.Set("Referer", stwBase+"/id3")

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("savetwitter: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("savetwitter http %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	var payload struct {
		Status string `json:"status"`
		Data   string `json:"data"`
		Msg    string `json:"msg"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", fmt.Errorf("savetwitter balas bukan json: %w", err)
	}
	if payload.Data == "" {
		if payload.Msg != "" {
			return "", errors.New(payload.Msg)
		}
		return "", errors.New("savetwitter nggak balikin data")
	}
	return payload.Data, nil
}
