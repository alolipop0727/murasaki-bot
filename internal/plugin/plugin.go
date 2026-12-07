// Package plugin — registry + kontrak plugin.
//
// Satu plugin = satu file, dikelompokkan per folder kategori:
//
//	plugins/download/twitter.go → package download
//	func init() { plugin.RegisterIn("download", plugin.Meta{Name: "twitter", ...}, twitterHandler) }
//
// Folder = kategori. RegisterIn yang nyetel Meta.Category, jadi keduanya
// nggak bisa melenceng.
//
// Handler nerima *plugin.Ctx yang udah diisi argumen, info chat, dan sender.
package plugin

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

type Meta struct {
	Name        string   `json:"name"`
	Alias       []string `json:"alias,omitempty"`
	Category    string   `json:"category"`
	Description string   `json:"description,omitempty"`
	Usage       string   `json:"usage,omitempty"`
	Example     string   `json:"example,omitempty"`
	OwnerOnly   bool     `json:"owner_only,omitempty"`
	AdminOnly   bool     `json:"admin_only,omitempty"` // di grup: harus admin grup
	GroupOnly   bool     `json:"group_only,omitempty"`
	PrivateOnly bool     `json:"private_only,omitempty"`
	Cooldown    int      `json:"cooldown,omitempty"` // detik
}

// Incoming — potongan pesan yang dibutuhin plugin. Nggak ada object protobuf
// biar plugin nggak perlu kenal whatsmeow.
type Incoming struct {
	Chat     string // JID chat
	Sender   string // nomor pengirim (digit)
	PushName string
	ID       string
	Text     string // teks lengkap pesan
	IsGroup  bool
	IsFromMe bool
	IsOwner  bool
	IsAdmin  bool
	// Timestamp waktu pesan dikirim server; dipakai buat mark-read manual.
	Timestamp time.Time
	// Mentions nomor yang di-tag di pesan, Quoted nomor pengirim pesan yang
	// di-reply. Dua-duanya digit saja.
	Mentions []string
	Quoted   string
}

// GroupMember — satu peserta grup, sudah dinormalisasi.
type GroupMember struct {
	Number string
	Admin  bool
	Super  bool
}

// Sender — jalur balik ke WhatsApp. Diisi client asli waktu jalan, diisi
// printer waktu `-test`, jadi plugin bisa dites tanpa konek.
type Sender interface {
	SendText(chat, text string) error
	SendImage(chat string, data []byte, mime, caption string) error
	SendVideo(chat string, data []byte, mime, caption string, seconds uint32) error
	SendAudio(chat string, data []byte, mime string) error
	SendDocument(chat, filename, mime, caption string, data []byte) error
	SendAlbum(chat string, items []AlbumItem) error
	SendViewOnce(chat string, data []byte, mime, caption string, video bool) error
	SendPoll(chat, question string, options []string) error
	Fetch(url string) ([]byte, error)

	// aksi tingkat akun, dipakai plugin owner
	SelfJID() string // nomor bot sendiri, "628xxx@s.whatsapp.net"
	Block(jid string, block bool) error
	JoinGroup(link string) (string, error) // balikin JID grup
	LeaveGroup(jid string) error
	CreateGroup(name string, members []string) (string, error)
	ProfilePicture(jid string) ([]byte, error)
	SetBio(text string) error
	MarkRead(chat, sender, id string, ts time.Time) error
	GroupInviteLink(groupJID string) (string, error)
	CreateChannel(name, desc string) (string, error)

	// aksi grup
	GroupParticipants(groupJID, action string, users ...string) (ok, failed []string, err error)
	GroupMembers(groupJID string) ([]GroupMember, error)
	SetGroupName(groupJID, name string) error
	SetGroupDescription(groupJID, desc string) error
	SetGroupAnnounce(groupJID string, on bool) error
	SetGroupLocked(groupJID string, on bool) error
	SendMention(chat, text string, mentions []string) error
}

type AlbumItem struct {
	Kind    string // "image" | "video"
	Data    []byte
	Mime    string
	Caption string
}

type Ctx struct {
	Ctx     context.Context
	In      *Incoming
	Args    []string // argumen setelah nama command
	Text    string   // teks mentah setelah command
	Command string
	Prefix  string
	S       Sender
}

type Handler func(*Ctx) error

type Plugin struct {
	Meta    Meta
	Handler Handler
}

var (
	mu    sync.RWMutex
	byKey = map[string]*Plugin{} // nama + alias
	all   []*Plugin
)

func Register(m Meta, h Handler) {
	if m.Name == "" || h == nil {
		panic("plugin: nama/handler kosong")
	}
	if m.Category == "" {
		m.Category = "general"
	}
	m.Name = strings.ToLower(m.Name)

	mu.Lock()
	defer mu.Unlock()
	if _, dup := byKey[m.Name]; dup {
		panic("plugin: duplikat nama " + m.Name)
	}
	p := &Plugin{Meta: m, Handler: h}
	byKey[m.Name] = p
	for _, a := range m.Alias {
		a = strings.ToLower(strings.TrimSpace(a))
		if a == "" {
			continue
		}
		if _, dup := byKey[a]; dup {
			panic("plugin: duplikat alias " + a)
		}
		byKey[a] = p
	}
	all = append(all, p)
}

// RegisterIn — Register dengan kategori dipaksa dari nama folder. Semua paket
// plugin kategori pakai ini, bukan Register langsung.
func RegisterIn(category string, m Meta, h Handler) {
	m.Category = category
	Register(m, h)
}

func Lookup(name string) (*Plugin, bool) {
	mu.RLock()
	defer mu.RUnlock()
	p, ok := byKey[strings.ToLower(name)]
	return p, ok
}

func All() []*Plugin {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]*Plugin, len(all))
	copy(out, all)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Meta.Category == out[j].Meta.Category {
			return out[i].Meta.Name < out[j].Meta.Name
		}
		return out[i].Meta.Category < out[j].Meta.Category
	})
	return out
}
