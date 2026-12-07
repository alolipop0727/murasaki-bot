// Package metrics — penghitung runtime kecil, dipakai bareng internal/wa dan
// plugins tanpa bikin siklus import.
package metrics

import (
	"sync/atomic"
	"time"
)

var (
	readsSent   atomic.Int64
	readsFailed atomic.Int64
	cmds        atomic.Int64
	latencyNs   atomic.Int64
)

func ReadSent()   { readsSent.Add(1) }
func ReadFailed() { readsFailed.Add(1) }

func Reads() (sent, failed int64) {
	return readsSent.Load(), readsFailed.Load()
}

// Hit — satu command yang benar-benar dieksekusi (bukan unknown/denied).
func Hit() { cmds.Add(1) }

// Hits — total command sejak proses hidup.
func Hits() int64 { return cmds.Load() }

// ObserveLatency — simpan durasi handler terakhir. Dipakai menu buat baris
// "response"; rata-rata nggak penting, angka terakhir lebih jujur.
func ObserveLatency(d time.Duration) { latencyNs.Store(int64(d)) }

// Latency — durasi handler terakhir (0 kalau belum ada).
func Latency() time.Duration { return time.Duration(latencyNs.Load()) }
