// Package state — state runtime yang harus selamat dari restart: daftar user
// dibanned dan mode AFK bot. Disimpan ke JSON, ditulis atomik lewat rename.
package state

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"time"
)

type AFK struct {
	Active bool      `json:"active"`
	Reason string    `json:"reason"`
	Since  time.Time `json:"since"`
}

type disk struct {
	Banned []string `json:"banned"`
	AFK    *AFK     `json:"afk,omitempty"`
}

var (
	mu   sync.Mutex
	file string
	data = disk{}
)

// Init — panggil sekali di main setelah config dibaca.
func Init(path string) {
	mu.Lock()
	defer mu.Unlock()
	file = path
	data = disk{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(raw, &data)
}

// Banned — true kalau salah satu kandidat nomor ada di daftar ban. Pencocokan
// pakai ekor nomor, sama seperti botwa (628xxx vs 08xxx tetap kena).
func Banned(nums ...string) bool {
	mu.Lock()
	defer mu.Unlock()
	for _, n := range nums {
		n = digits(n)
		if n == "" {
			continue
		}
		for _, b := range data.Banned {
			b = digits(b)
			if b == "" {
				continue
			}
			if n == b || strings.HasSuffix(n, b) || strings.HasSuffix(b, n) {
				return true
			}
		}
	}
	return false
}

// Ban — tambah nomor. false kalau udah ada.
func Ban(num string) bool {
	mu.Lock()
	defer mu.Unlock()
	num = digits(num)
	if num == "" {
		return false
	}
	for _, b := range data.Banned {
		if digits(b) == num {
			return false
		}
	}
	data.Banned = append(data.Banned, num)
	persistLocked()
	return true
}

// Unban — buang nomor. false kalau nggak ketemu.
func Unban(num string) bool {
	mu.Lock()
	defer mu.Unlock()
	num = digits(num)
	if num == "" {
		return false
	}
	for i, b := range data.Banned {
		if digits(b) == num {
			data.Banned = append(data.Banned[:i], data.Banned[i+1:]...)
			persistLocked()
			return true
		}
	}
	return false
}

// BanList — salinan daftar ban, urut sesuai waktu masuk.
func BanList() []string {
	mu.Lock()
	defer mu.Unlock()
	out := make([]string, len(data.Banned))
	copy(out, data.Banned)
	return out
}

// SetAFK — nyalain/matiin mode AFK. Alasan diabaikan waktu mati.
func SetAFK(active bool, reason string) AFK {
	mu.Lock()
	defer mu.Unlock()
	if !active {
		prev := AFK{}
		if data.AFK != nil {
			prev = *data.AFK
		}
		prev.Active = false
		data.AFK = &prev
		persistLocked()
		return prev
	}
	a := AFK{Active: true, Reason: strings.TrimSpace(reason), Since: time.Now()}
	data.AFK = &a
	persistLocked()
	return a
}

// AFKActive — state AFK sekarang, kalau aktif.
func AFKActive() (AFK, bool) {
	mu.Lock()
	defer mu.Unlock()
	if data.AFK == nil || !data.AFK.Active {
		return AFK{}, false
	}
	return *data.AFK, true
}

func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func persistLocked() {
	if file == "" {
		return
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, file)
}
