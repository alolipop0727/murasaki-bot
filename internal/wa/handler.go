package wa

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"

	"wa-go/internal/config"
	"wa-go/internal/human"
	"wa-go/internal/limit"
	"wa-go/internal/metrics"
	"wa-go/internal/plugin"
	"wa-go/internal/state"
)

// Dispatcher — jembatan events whatsmeow ke registry plugin. Semua setelan
// (prefix, owner, autoread, typing, self mode) dibaca dari config tiap pesan,
// bukan di-cache di struct, biar plugin owner bisa ngubahnya tanpa restart.
type Dispatcher struct {
	Bot *Bot

	mu        sync.Mutex
	cooldowns map[string]time.Time
}

func NewDispatcher(bot *Bot) *Dispatcher {
	return &Dispatcher{Bot: bot, cooldowns: map[string]time.Time{}}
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

// owners — daftar nomor owner sebagai set, dibangun ulang tiap pesan. Murah
// (beberapa string) dan selalu ikut config terbaru.
func owners(cfg *config.Config) map[string]bool {
	own := make(map[string]bool, len(cfg.Owners))
	for _, o := range cfg.Owners {
		if u := digits(o); u != "" {
			own[u] = true
		}
	}
	return own
}

// HandleEvent dipasang ke whatsmeow lewat AddEventHandler.
func (d *Dispatcher) HandleEvent(raw any) {
	evt, ok := raw.(*events.Message)
	if !ok {
		return
	}
	cfg := config.Get()

	if cfg.AutoRead {
		d.markRead(evt)
	}
	text := messageText(evt)
	if text == "" {
		return
	}

	cmd, args, rest, prefix, ok := parseCommand(text, cfg.Prefix)
	if !ok {
		return
	}
	mentions, quoted := quotedInfo(evt.Message)

	p, found := plugin.Lookup(cmd)
	if !found {
		return
	}

	cands := d.senderCandidates(evt)
	sender := cands[0]
	owner := evt.Info.IsFromMe
	if !owner {
		own := owners(cfg)
		for _, c := range cands {
			if own[c] {
				owner = true
				sender = c
				break
			}
		}
	}

	// user yang dibanned nggak bisa pakai bot sama sekali, kecuali owner.
	if !owner && state.Banned(cands...) {
		fmt.Printf("[wa] tolak banned %v\n", cands)
		_ = d.Bot.SendText(evt.Info.Chat.String(), "kamu dibanned dari bot ini.")
		return
	}

	// mode self: cuma owner yang dilayani, sisanya diem.
	if cfg.SelfMode && !owner {
		return
	}

	// mode chat: bot cuma aktif di grup / cuma di chat pribadi. owner tetap
	// dilayani di mana pun.
	// kunci grup: kalau diisi, bot cuma ngelayanin chat itu (owner tetap
	// dilayani) sampai `.onlythisgrup` dibuka lagi.
	if cfg.LockedGroup != "" && evt.Info.Chat.String() != cfg.LockedGroup && !owner {
		return
	}

	switch cfg.ChatMode {
	case "group":
		if !evt.Info.IsGroup && !owner {
			_ = d.Bot.SendText(evt.Info.Chat.String(), "bot cuma aktif di grup.")
			return
		}
	case "private":
		if evt.Info.IsGroup && !owner {
			_ = d.Bot.SendText(evt.Info.Chat.String(), "bot cuma aktif di chat pribadi.")
			return
		}
	}

	// admin-only: mode global (config) atau command yang memang butuh admin
	// grup. Owner lolos tanpa ngecek, karena owner nggak selalu admin di grup
	// orang.
	isAdmin := false
	if evt.Info.IsGroup && (cfg.AdminOnly || p.Meta.AdminOnly) && !owner {
		if !d.Bot.IsGroupAdmin(evt.Info.Chat.String(), cands...) {
			if p.Meta.AdminOnly {
				_ = d.Bot.SendText(evt.Info.Chat.String(), "command ini cuma buat admin grup.")
			}
			return
		}
		isAdmin = true
	}

	// mode AFK: user lain cuma dapat alasan AFK, owner tetap bisa command.
	if afk, active := state.AFKActive(); active && !owner {
		msg := "bot lagi afk"
		if afk.Reason != "" {
			msg += " — " + afk.Reason
		}
		_ = d.Bot.SendText(evt.Info.Chat.String(), msg)
		return
	}

	if p.Meta.OwnerOnly && !owner {
		// kalau ini kepicu, barisnya langsung nunjukin bentuk JID yang datang.
		fmt.Printf("[wa] tolak owner-only %s: kandidat=%v chat=%s fromMe=%v\n",
			p.Meta.Name, cands, evt.Info.Chat, evt.Info.IsFromMe)
		_ = d.Bot.SendText(evt.Info.Chat.String(), "command ini cuma buat owner.")
		return
	}
	if p.Meta.GroupOnly && !evt.Info.IsGroup {
		_ = d.Bot.SendText(evt.Info.Chat.String(), "command ini cuma jalan di grup.")
		return
	}
	if p.Meta.PrivateOnly && evt.Info.IsGroup {
		_ = d.Bot.SendText(evt.Info.Chat.String(), "command ini cuma jalan di chat pribadi.")
		return
	}

	if st, ok := limit.Consume(sender, owner); !ok {
		_ = d.Bot.SendText(evt.Info.Chat.String(), fmt.Sprintf(
			"kuota harian habis (%d/%d). reset %s lagi.",
			st.Used, st.Max, human.Duration(time.Until(st.ResetAt))))
		return
	}

	key := sender + ":" + p.Meta.Name
	if left := d.cooldownLeft(key); left > 0 {
		_ = d.Bot.SendText(evt.Info.Chat.String(), fmt.Sprintf("sabar %ds lagi.", int(left.Seconds())+1))
		return
	}
	if p.Meta.Cooldown > 0 {
		d.setCooldown(key, time.Duration(p.Meta.Cooldown)*time.Second)
	}

	in := &plugin.Incoming{
		Chat:      evt.Info.Chat.String(),
		Sender:    sender,
		PushName:  evt.Info.PushName,
		ID:        evt.Info.ID,
		Text:      text,
		IsGroup:   evt.Info.IsGroup,
		IsFromMe:  evt.Info.IsFromMe,
		IsOwner:   owner,
		IsAdmin:   isAdmin,
		Timestamp: evt.Info.Timestamp,
		Mentions:  mentions,
		Quoted:    quoted,
	}

	typing := cfg.SendTyping
	if typing {
		d.sendPresence(evt, types.ChatPresenceComposing, types.ChatPresenceMediaText)
	}
	go func() {
		if typing {
			defer d.sendPresence(evt, types.ChatPresencePaused, "")
		}
		metrics.Hit()
		started := time.Now()
		err := p.Handler(&plugin.Ctx{
			Ctx:     context.Background(),
			In:      in,
			Args:    args,
			Text:    rest,
			Command: cmd, // alias yang diketik, bukan nama utama

			Prefix: prefix,
			S:      d.Bot,
		})
		metrics.ObserveLatency(time.Since(started))
		if err != nil && config.Get().ReplyError {
			_ = d.Bot.SendText(in.Chat, "❌ "+err.Error())
		}
	}()
}

// senderCandidates — semua bentuk nomor pengirim yang bisa dicocokin ke daftar
// owner. WhatsApp bisa ngirim DM pakai LID (server "lid"); LID bukan nomor
// telepon, jadi pemetaan PN-nya diminta ke store. SenderAlt dipakai kalau ada,
// dan di chat pribadi JID chat itu sendiri juga kandidat (chat = lawan bicara).
func (d *Dispatcher) senderCandidates(evt *events.Message) []string {
	out := make([]string, 0, 4)
	seen := map[string]bool{}
	add := func(raw string) {
		u := digits(raw)
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		out = append(out, u)
	}
	add(evt.Info.Sender.User)
	add(evt.Info.SenderAlt.User)

	if s := evt.Info.Sender; s.Server == types.HiddenUserServer || s.Server == types.HostedLIDServer {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		pn, err := d.Bot.Client.Store.LIDs.GetPNForLID(ctx, s.ToNonAD())
		cancel()
		if err != nil {
			fmt.Printf("[wa] LID %s tanpa mapping PN: %v\n", s, err)
		} else {
			add(pn.User)
		}
	}
	if !evt.Info.IsGroup {
		add(evt.Info.Chat.User)
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

// sendPresence — indikator "sedang menulis" di chat. Dipanggil sebelum
// handler jalan dan dilepas lagi (paused) pas handler selesai, jadi selama
// proses unduh lama statusnya tetap composing.
func (d *Dispatcher) sendPresence(evt *events.Message, state types.ChatPresence, media types.ChatPresenceMedia) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := d.Bot.Client.SendChatPresence(ctx, evt.Info.Chat, state, media); err != nil {
		fmt.Printf("[wa] chatstate %s gagal chat=%s: %v\n", state, evt.Info.Chat, err)
	}
}

func (d *Dispatcher) cooldownLeft(key string) time.Duration {
	d.mu.Lock()
	defer d.mu.Unlock()
	until, ok := d.cooldowns[key]
	if !ok {
		return 0
	}
	if time.Now().After(until) {
		delete(d.cooldowns, key)
		return 0
	}
	return time.Until(until)
}

func (d *Dispatcher) setCooldown(key string, dur time.Duration) {
	d.mu.Lock()
	d.cooldowns[key] = time.Now().Add(dur)
	d.mu.Unlock()
}

// markRead — centang biru otomatis buat chat pribadi & grup. Jalan di
// goroutine sendiri biar nggak nahan dispatch; status/broadcast/newsletter
// dan pesan sendiri di-skip.
//
// Catatan: WhatsApp benerima DM dalam dua bentuk JID — PN (`s.whatsapp.net`)
// dan LID (`lid`, sejak rollout 2025). Dua-duanya harus lolos, kalau nggak
// read receipt cuma kekirim buat sebagian chat.
func (d *Dispatcher) markRead(evt *events.Message) {
	if evt.Info.IsFromMe || evt.Info.ID == "" {
		return
	}
	switch evt.Info.Chat.Server {
	case types.BroadcastServer, types.NewsletterServer:
		return
	}
	id, chat, sender, ts := evt.Info.ID, evt.Info.Chat, evt.Info.Sender, evt.Info.Timestamp
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := d.Bot.Client.MarkRead(ctx, []types.MessageID{id}, ts, chat, sender); err != nil {
			metrics.ReadFailed()
			fmt.Printf("[wa] markread gagal chat=%s sender=%s id=%s: %v\n", chat, sender, id, err)
			return
		}
		metrics.ReadSent()
	}()
}

// quotedInfo — nomor yang di-mention dan pengirim pesan yang di-reply.
// ContextInfo nempel di extended text atau caption media.
func quotedInfo(m *waE2E.Message) (mentions []string, quoted string) {
	if m == nil {
		return nil, ""
	}
	ci := m.GetExtendedTextMessage().GetContextInfo()
	if ci == nil {
		ci = m.GetImageMessage().GetContextInfo()
	}
	if ci == nil {
		ci = m.GetVideoMessage().GetContextInfo()
	}
	if ci == nil {
		ci = m.GetDocumentMessage().GetContextInfo()
	}
	if ci == nil {
		return nil, ""
	}
	for _, j := range ci.GetMentionedJID() {
		if d := digits(j); d != "" {
			mentions = append(mentions, d)
		}
	}
	return mentions, digits(ci.GetParticipant())
}

func messageText(evt *events.Message) string {
	m := evt.Message
	if m == nil {
		return ""
	}
	if t := m.GetConversation(); t != "" {
		return t
	}
	if t := m.GetExtendedTextMessage().GetText(); t != "" {
		return t
	}
	if c := m.GetImageMessage().GetCaption(); c != "" {
		return c
	}
	if c := m.GetVideoMessage().GetCaption(); c != "" {
		return c
	}
	if c := m.GetDocumentMessage().GetCaption(); c != "" {
		return c
	}
	return ""
}

func parseCommand(text string, prefixes []string) (cmd string, args []string, rest, prefix string, ok bool) {
	text = strings.TrimSpace(text)
	for _, p := range prefixes {
		if p == "" || !strings.HasPrefix(text, p) {
			continue
		}
		body := strings.TrimSpace(text[len(p):])
		if body == "" {
			return "", nil, "", p, false
		}
		fields := strings.Fields(body)
		if len(fields) == 0 {
			return "", nil, "", p, false
		}
		cmd = strings.ToLower(fields[0])
		args = fields[1:]
		rest = strings.TrimSpace(body[len(fields[0]):])
		return cmd, args, rest, p, true
	}
	return "", nil, "", "", false
}

// ParseCommand — versi ekspor, dipakai main.go buat mode -test.
func ParseCommand(text string, prefixes []string) (cmd string, args []string, rest, prefix string, ok bool) {
	return parseCommand(text, prefixes)
}
