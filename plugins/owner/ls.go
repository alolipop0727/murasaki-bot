package owner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"wa-go/internal/human"
	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "ls",
		Alias:       []string{"dir", "listfile"},
		Description: "lihat isi folder",
		Usage:       "ls [path]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, lsHandler)
}

func lsHandler(c *plugin.Ctx) error {
	rel := strings.TrimSpace(c.Text)
	if rel == "" {
		rel = "."
	}
	target, err := filepath.Abs(rel)
	if err != nil {
		return err
	}
	st, err := os.Stat(target)
	if err != nil {
		return tulis(c, "❌ nggak ada: "+rel)
	}
	if !st.IsDir() {
		return tulis(c, "📄 "+filepath.Base(target)+"\n"+human.Bytes(st.Size()))
	}

	entries, err := os.ReadDir(target)
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool {
		di, dj := entries[i].IsDir(), entries[j].IsDir()
		if di != dj {
			return di
		}
		return entries[i].Name() < entries[j].Name()
	})

	var b strings.Builder
	b.WriteString("📂 *" + relOrDot(target) + "*\n")
	var nDir, nFile int
	for _, e := range entries {
		if e.IsDir() {
			nDir++
			b.WriteString("📁 " + e.Name() + "/\n")
			continue
		}
		nFile++
		size := int64(0)
		if info, ierr := e.Info(); ierr == nil {
			size = info.Size()
		}
		b.WriteString("· " + e.Name() + "  " + human.Bytes(size) + "\n")
	}
	b.WriteString("\n" + itoa(nDir) + " folder · " + itoa(nFile) + " file")
	return kirimPotong(c, b.String())
}

// relOrDot — tampilkan path relatif ke cwd biar pendek.
func relOrDot(abs string) string {
	wd, err := os.Getwd()
	if err != nil {
		return abs
	}
	if rel, err := filepath.Rel(wd, abs); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return abs
}

// kirimPotong — jaga pesan tetap di bawah plafon WhatsApp; potong di akhir
// dengan penanda.
func kirimPotong(c *plugin.Ctx, s string) error {
	const max = 3500
	r := []rune(s)
	if len(r) > max {
		s = string(r[:max]) + "\n… (dipotong)"
	}
	return tulis(c, s)
}
