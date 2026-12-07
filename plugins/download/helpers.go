package download

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

// Helper bersama plugin download. Semuanya murni HTTP/teks — nggak ada state.

const (
	// desktopUA — UA yang lolos di kebanyakan CDN media.
	desktopUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36"
	// maxMedia — plafon ukuran satu file yang mau ditahan di memori.
	maxMedia = 100 * 1024 * 1024
)

var (
	reTag    = regexp.MustCompile(`(?s)<[^>]+>`)
	reSpaces = regexp.MustCompile(`\s+`)
)

// httpGet — unduh media dengan batas ukuran, referer opsional.
func httpGet(client *http.Client, rawurl, referer, ua string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "*/*")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("unduh media http %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("media kegedean (>%d MB)", limit>>20)
	}
	if len(data) == 0 {
		return nil, errors.New("media kosong")
	}
	return data, nil
}

// plainText — buang tag HTML, unescape entitas, rapetin spasi.
func plainText(fragment string) string {
	plain := reTag.ReplaceAllString(fragment, " ")
	plain = strings.NewReplacer("&amp;", "&", "&#39;", "'", "&quot;", `"`, "&nbsp;", " ").Replace(plain)
	return strings.TrimSpace(reSpaces.ReplaceAllString(plain, " "))
}

// clip — potong ke n rune, tambah elipsis kalau kepotong.
func clip(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if max <= 0 || len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "…"
}

// orDefault — balikin fallback kalau string kosong.
func orDefault(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}
