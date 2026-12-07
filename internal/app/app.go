// Package app — info tingkat proses yang dipakai lintas paket plugin.
package app

import "time"

// StartAt — waktu paket app di-init. Dipakai sebagai patokan uptime, jadi
// sama di semua plugin (ping, uptime, stats).
var StartAt = time.Now()

// Uptime — umur proses, bukan umur koneksi WhatsApp.
func Uptime() time.Duration { return time.Since(StartAt) }
