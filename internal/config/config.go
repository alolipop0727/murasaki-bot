// Package config — satu sumber kebenaran buat semua yang bisa diubah tanpa
// nimpa binary: identitas bot, foto menu, zona waktu, prefix, owner.
//
// Dipakai main (load/save) dan plugin (baca lewat Get, ubah lewat Update).
// Get balikin pointer ke object yang nggak pernah dimutasi; Update bikin salinan
// baru terus nukar pointer, jadi pembaca nggak pernah lihat state setengah jadi.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

type Config struct {
	// identitas — yang muncul di menu
	BotName    string `json:"bot_name"`
	BotVersion string `json:"bot_version"`
	OwnerName  string `json:"owner_name"`
	MenuPhoto  string `json:"menu_photo"`
	MenuNote   string `json:"menu_note"`
	Timezone   string `json:"timezone"`

	// kuota harian pengirim biasa; owner nggak kena
	UserLimit  int    `json:"user_limit"`
	LimitReset string `json:"limit_reset"`

	// perilaku
	SelfMode    bool   `json:"self_mode"`    // cuma owner yang bisa pakai command
	ChatMode    string `json:"chat_mode"`    // all | group | private
	AdminOnly   bool   `json:"admin_only"`   // di grup, cuma admin yang dilayani
	LockedGroup string `json:"locked_group"` // kosong = semua chat; isi = cuma grup ini
	AntiCall    bool   `json:"anti_call"`    // tolak panggilan masuk otomatis
	AutoRead    bool   `json:"auto_read"`    // centang biru otomatis
	SendTyping  bool   `json:"send_typing"`  // indikator "sedang menulis"
	ReplyError  bool   `json:"reply_on_error"`

	// jalur bot
	Prefix        []string `json:"prefix"`
	Owners        []string `json:"owners"`
	SessionDB     string   `json:"session_db"`
	LogLevel      string   `json:"log_level"`
	MaxDownloadMB int      `json:"max_download_mb"`
}

func Default() *Config {
	return &Config{
		BotName:       "Murasaki",
		BotVersion:    "0.0.1",
		OwnerName:     "Owner",
		UserLimit:     25,
		LimitReset:    "04:00",
		MenuPhoto:     "",
		MenuNote:      "",
		Timezone:      "Asia/Jakarta",
		Prefix:        []string{".", "!", "/"},
		Owners:        []string{},
		SessionDB:     "session.db",
		LogLevel:      "INFO",
		MaxDownloadMB: 96,
		SelfMode:      false,
		ChatMode:      "all",
		AdminOnly:     false,
		AntiCall:      true,
		AutoRead:      true,
		SendTyping:    true,
		ReplyError:    true,
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if werr := cfg.Save(path); werr != nil {
				return nil, werr
			}
			setPath(path)
			return cfg, nil
		}
		return nil, fmt.Errorf("baca config: %w", err)
	}
	if err := json.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if len(cfg.Prefix) == 0 {
		cfg.Prefix = []string{"."}
	}
	if cfg.MaxDownloadMB <= 0 {
		cfg.MaxDownloadMB = 96
	}
	if cfg.SessionDB == "" {
		cfg.SessionDB = "session.db"
	}
	if cfg.BotName == "" {
		cfg.BotName = "Murasaki"
	}
	if cfg.Timezone == "" {
		cfg.Timezone = "Asia/Jakarta"
	}
	if cfg.BotVersion == "" {
		cfg.BotVersion = "0.0.1"
	}
	if cfg.LimitReset == "" {
		cfg.LimitReset = "04:00"
	}
	switch cfg.ChatMode {
	case "all", "group", "private":
	default:
		cfg.ChatMode = "all"
	}
	setPath(path)
	return cfg, nil
}

func (c *Config) Save(path string) error {
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o600)
}

var (
	mu      sync.RWMutex
	current *Config
	curPath string
)

func setPath(p string) {
	mu.Lock()
	curPath = p
	mu.Unlock()
}

// Set — dipanggil main setelah config berhasil dibaca.
func Set(c *Config) {
	mu.Lock()
	current = c
	mu.Unlock()
}

// Get — config aktif. Sebelum Set (misal dipanggil aneh-aneh), balikin default
// biar nggak ada nil deref.
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	if current == nil {
		return Default()
	}
	return current
}

// Update — ubah salinan config, tuker ke pembaca, lalu tulis ke disk. Salinan
// itu shallow, jadi jangan mutasi slice di tempat: bikin slice baru.
// Perubahan tetap jalan di memori walau penulisan disk gagal.
func Update(fn func(*Config)) error {
	mu.Lock()
	c := Default()
	if current != nil {
		*c = *current
	}
	fn(c)
	current = c
	path := curPath
	mu.Unlock()

	if path == "" {
		return nil
	}
	return c.Save(path)
}
