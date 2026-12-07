// Package human — format angka jadi teks yang enak dibaca di chat.
package human

import (
	"fmt"
	"time"
)

// Duration — "2h 13m 4s". Satuan nol di depan dilewati, detik selalu tampil.
func Duration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	d = d.Round(time.Second)
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	secs := int(d.Seconds()) % 60

	out := ""
	if days > 0 {
		out += fmt.Sprintf("%dd ", days)
	}
	if hours > 0 || days > 0 {
		out += fmt.Sprintf("%dh ", hours)
	}
	if mins > 0 || hours > 0 || days > 0 {
		out += fmt.Sprintf("%dm ", mins)
	}
	out += fmt.Sprintf("%ds", secs)
	return out
}

// UniBold — huruf/angka ASCII jadi Mathematical Sans-Serif Bold (𝗠𝘂𝗿𝗮𝘀𝗮𝗸𝗶).
// Yang di luar ASCII dibiarkan apa adanya, jadi emoji/spasi tetap utuh.
func UniBold(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			r = 0x1D5D4 + (r - 'A')
		case r >= 'a' && r <= 'z':
			r = 0x1D5EE + (r - 'a')
		case r >= '0' && r <= '9':
			r = 0x1D7EC + (r - '0')
		}
		out = append(out, r)
	}
	return string(out)
}

var hariID = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

var hariShortID = [...]string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}

var bulanShortID = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

var bulanID = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember"}

// DateID — "Rabu, 07 Desember 2026".
func DateID(t time.Time) string {
	return fmt.Sprintf("%s, %02d %s %d", hariID[int(t.Weekday())], t.Day(), bulanID[int(t.Month())-1], t.Year())
}

// DateShortID — "Sen, 07 Des 2026". Dipakai kalau ruang mepet (caption foto).
func DateShortID(t time.Time) string {
	return fmt.Sprintf("%s, %02d %s %d", hariShortID[int(t.Weekday())], t.Day(), bulanShortID[int(t.Month())-1], t.Year())
}

// Bytes — 1234 → "1.21 KB".
func Bytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
