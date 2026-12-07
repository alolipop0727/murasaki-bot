// Package sysinfo — baca statistik host dari /proc, buat baris "server" di
// menu. Linux only; angka nol kalau file-nya nggak ada.
package sysinfo

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

type Server struct {
	Load1     float64
	MemUsed   uint64
	MemTotal  uint64
	DiskUsed  uint64
	DiskTotal uint64
	Cores     int
}

// Read — sekali baca semua; kalau ada yang gagal, bagian itu nol.
func Read() Server {
	s := Server{Cores: runtime.NumCPU()}
	s.Load1 = load1()
	if total, avail, ok := meminfo(); ok {
		s.MemTotal = total
		if avail < total {
			s.MemUsed = total - avail
		}
	}
	if used, total, ok := disk("/"); ok {
		s.DiskUsed, s.DiskTotal = used, total
	}
	return s
}

// DiskPct — persen terpakai, bulat.
func (s Server) DiskPct() int {
	if s.DiskTotal == 0 {
		return 0
	}
	return int(s.DiskUsed * 100 / s.DiskTotal)
}

func load1() float64 {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(f[0], 64)
	return v
}

// meminfo — MemTotal & MemAvailable (kB → byte).
func meminfo() (total, avail uint64, ok bool) {
	raw, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		v, err := strconv.ParseUint(f[1], 10, 64)
		if err != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			total = v * 1024
		case "MemAvailable:":
			avail = v * 1024
		}
	}
	return total, avail, total > 0
}

// disk — pemakaian filesystem tempat path berada.
func disk(path string) (used, total uint64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, 0, false
	}
	total = st.Blocks * uint64(st.Bsize)
	free := st.Bavail * uint64(st.Bsize)
	if free > total {
		free = total
	}
	return total - free, total, true
}
