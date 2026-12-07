// Package limit — kuota command harian per pengirim, reset jam 04:00 WIB
// (bisa diatur lewat config). Disimpan ke JSON jadi restart nggak ngasih
// limit baru.
package limit

import (
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// State — potret kuota satu user. Exempt = owner / limit dimatikan.
type State struct {
	Used    int
	Max     int
	ResetAt time.Time
	Exempt  bool
}

// Left — sisa kuota; -1 kalau exempt.
func (s State) Left() int {
	if s.Exempt || s.Max <= 0 {
		return -1
	}
	if s.Used >= s.Max {
		return 0
	}
	return s.Max - s.Used
}

type entry struct {
	Used   int    `json:"used"`
	Period string `json:"period"` // tanggal batas reset "2006-01-02"
}

var (
	mu     sync.Mutex
	file   string
	loc    = time.FixedZone("WIB", 7*3600)
	max    int
	resetH = 4
	resetM = 0
	users  = map[string]*entry{}
)

// Init — panggil sekali setelah config dibaca. resetHHMM format "04:00".
func Init(path string, perDay int, location *time.Location, resetHHMM string) {
	mu.Lock()
	defer mu.Unlock()

	file = path
	max = perDay
	if location != nil {
		loc = location
	}
	if h, m, ok := parseHHMM(resetHHMM); ok {
		resetH, resetM = h, m
	}

	users = map[string]*entry{}
	if raw, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(raw, &users)
	}
}

// Max — plafon kuota harian yang aktif sekarang.
func Max() int {
	mu.Lock()
	defer mu.Unlock()
	return max
}

// SetMax — ubah plafon tanpa restart. Entries lama tetap, cuma dibandingkan ke
// plafon baru.
func SetMax(n int) {
	mu.Lock()
	defer mu.Unlock()
	max = n
}

// ResetUser — kosongkan pemakaian satu user (buat `.resetlimit`).
func ResetUser(user string) {
	mu.Lock()
	defer mu.Unlock()
	delete(users, user)
	persistLocked()
}

// Peek — baca kuota tanpa motong.
func Peek(user string, exempt bool) State {
	mu.Lock()
	defer mu.Unlock()

	period, next := window(time.Now())
	if exempt || max <= 0 {
		return State{Max: max, ResetAt: next, Exempt: true}
	}
	used := 0
	if e := users[user]; e != nil && e.Period == period {
		used = e.Used
	}
	return State{Used: used, Max: max, ResetAt: next}
}

// Consume — potong satu kuota. ok=false kalau udah habis (handler nggak boleh
// jalan).
func Consume(user string, exempt bool) (State, bool) {
	mu.Lock()
	defer mu.Unlock()

	period, next := window(time.Now())
	if exempt || max <= 0 {
		return State{Max: max, ResetAt: next, Exempt: true}, true
	}

	e := users[user]
	if e == nil || e.Period != period {
		e = &entry{Period: period}
		users[user] = e
	}
	if e.Used >= max {
		return State{Used: e.Used, Max: max, ResetAt: next}, false
	}
	e.Used++
	persistLocked()
	return State{Used: e.Used, Max: max, ResetAt: next}, true
}

// window — batas reset terakhir (tanggal) dan reset berikutnya.
func window(now time.Time) (period string, next time.Time) {
	y, m, d := now.Date()
	start := time.Date(y, m, d, resetH, resetM, 0, 0, loc)
	if now.Before(start) {
		start = start.AddDate(0, 0, -1)
	}
	return start.Format("2006-01-02"), start.AddDate(0, 0, 1)
}

func parseHHMM(s string) (h, m int, ok bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

// persistLocked — tulis utuh ke file, ganti atomik lewat rename. Dipanggil
// dengan mu udah dipegang.
func persistLocked() {
	if file == "" {
		return
	}
	raw, err := json.Marshal(users)
	if err != nil {
		return
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, file)
}
