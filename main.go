// wa-go — WhatsApp bot plugin-based, satu binary tanpa runtime.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"wa-go/internal/config"
	"wa-go/internal/limit"
	"wa-go/internal/plugin"
	"wa-go/internal/state"
	"wa-go/internal/wa"

	_ "wa-go/plugins/download"
	_ "wa-go/plugins/group"
	_ "wa-go/plugins/info"
	_ "wa-go/plugins/media"
	_ "wa-go/plugins/owner"
)

func main() {
	var (
		cfgPath = flag.String("config", "config.json", "path config json")
		pair    = flag.String("pair", "", "login pakai pairing code ke nomor ini (628xxx)")
		qr      = flag.Bool("qr", false, "login pakai QR di terminal")
		test    = flag.String("test", "", "jalanin satu command tanpa konek WhatsApp")
		list    = flag.Bool("list", false, "daftar plugin yang kedaftar")
	)
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		fatal(err)
	}
	config.Set(cfg)
	os.Setenv("WA_SESSION_DB", cfg.SessionDB)

	loc, lerr := time.LoadLocation(cfg.Timezone)
	if lerr != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	limit.Init("limits.json", cfg.UserLimit, loc, cfg.LimitReset)
	state.Init("state.json")

	if *list {
		printPlugins(cfg)
		return
	}
	if *test != "" {
		runTest(*test, cfg)
		return
	}

	ctx := context.Background()
	container, err := wa.NewStore(ctx, cfg.SessionDB, cfg.LogLevel)
	if err != nil {
		fatal(err)
	}
	defer container.Close()

	cli, fresh, err := wa.NewClient(ctx, container, cfg.LogLevel)
	if err != nil {
		fatal(err)
	}

	if fresh {
		fmt.Printf("sesi belum ada di %s\n", cfg.SessionDB)
		switch {
		case *pair != "":
			if err := wa.PairWithPhone(ctx, cli, *pair); err != nil {
				fatal(err)
			}
		case *qr:
			if err := wa.LoginWithQR(ctx, cli); err != nil {
				fatal(err)
			}
		default:
			fmt.Println("jalanin dengan -pair <nomor> atau -qr dulu buat login.")
			os.Exit(2)
		}
	}

	dispatcher := wa.NewDispatcher(wa.NewBot(cli, cfg.MaxDownloadMB))
	if err := wa.Run(ctx, cli, dispatcher); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "fatal:", err)
	os.Exit(1)
}

func printPlugins(cfg *config.Config) {
	all := plugin.All()
	cats := make([]string, 0, 8)
	seen := map[string]bool{}
	for _, p := range all {
		if !seen[p.Meta.Category] {
			seen[p.Meta.Category] = true
			cats = append(cats, p.Meta.Category)
		}
	}
	fmt.Printf("wa-go · %d plugin · %s %s/%s\n\n", len(all), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	prefix := "."
	if len(cfg.Prefix) > 0 {
		prefix = cfg.Prefix[0]
	}
	for _, cat := range cats {
		fmt.Printf("[%s]\n", cat)
		for _, p := range all {
			if p.Meta.Category != cat {
				continue
			}
			names := p.Meta.Name
			if len(p.Meta.Alias) > 0 {
				names += " (" + strings.Join(p.Meta.Alias, ", ") + ")"
			}
			flag := ""
			if p.Meta.OwnerOnly {
				flag = " [owner]"
			}
			fmt.Printf("  %s%s%s — %s\n", prefix, names, flag, p.Meta.Description)
		}
		fmt.Println()
	}
}

// runTest — jalanin handler plugin tanpa WhatsApp. Sender palsu cuma nge-print
// payload, tapi unduhan media tetap HTTP beneran.
func runTest(input string, cfg *config.Config) {
	cmd, args, rest, _, ok := wa.ParseCommand(input, cfg.Prefix)
	if !ok {
		cmd, args, rest, _, ok = wa.ParseCommand("."+strings.TrimSpace(input), cfg.Prefix)
	}
	if !ok {
		fatal(fmt.Errorf("command kosong di %q", input))
	}

	p, found := plugin.Lookup(cmd)
	if !found {
		fatal(fmt.Errorf("plugin %q nggak ada (pakai -list)", cmd))
	}

	sender := &testSender{
		client: &http.Client{Timeout: 3 * time.Minute},
		chat:   "test@s.whatsapp.net",
	}
	prefix := "."
	if len(cfg.Prefix) > 0 {
		prefix = cfg.Prefix[0]
	}

	fmt.Printf("> %s%s %s\n", prefix, p.Meta.Name, rest)
	started := time.Now()
	err := p.Handler(&plugin.Ctx{
		Ctx: context.Background(),
		In: &plugin.Incoming{
			Chat:      sender.chat,
			Sender:    "0",
			PushName:  "test",
			Text:      input,
			IsOwner:   true,
			IsFromMe:  true,
			ID:        "TESTMSGID",
			Timestamp: time.Now(),
		},
		Args:    args,
		Text:    rest,
		Command: cmd,
		Prefix:  prefix,
		S:       sender,
	})
	fmt.Printf("\n[done] %.2fs\n", time.Since(started).Seconds())
	if err != nil {
		fatal(err)
	}
}

type testSender struct {
	client *http.Client
	chat   string
}

func (t *testSender) SendText(chat, text string) error {
	fmt.Printf("[text] %s\n", text)
	return nil
}

func (t *testSender) SendImage(chat string, data []byte, mime, caption string) error {
	fmt.Printf("[image] %s %s cap=%s\n", humanBytes(int64(len(data))), emptyAs(mime, "auto"), quote(caption))
	return nil
}

func (t *testSender) SendVideo(chat string, data []byte, mime, caption string, seconds uint32) error {
	fmt.Printf("[video] %s %s %ds cap=%s\n", humanBytes(int64(len(data))), emptyAs(mime, "video/mp4"), seconds, quote(caption))
	return nil
}

func (t *testSender) SendAudio(chat string, data []byte, mime string) error {
	fmt.Printf("[audio] %s %s\n", humanBytes(int64(len(data))), emptyAs(mime, "audio/mpeg"))
	return nil
}

func (t *testSender) SendDocument(chat, filename, mime, caption string, data []byte) error {
	fmt.Printf("[document] %s name=%s %s cap=%s\n", humanBytes(int64(len(data))), emptyAs(filename, "file"), emptyAs(mime, "application/octet-stream"), quote(caption))
	return nil
}

func (t *testSender) SendAlbum(chat string, items []plugin.AlbumItem) error {
	fmt.Printf("[album] %d item\n", len(items))
	for i, it := range items {
		fmt.Printf("  #%d %s %s %s cap=%s\n", i+1, it.Kind, humanBytes(int64(len(it.Data))), emptyAs(it.Mime, "auto"), quote(it.Caption))
	}
	return nil
}

func (t *testSender) SendViewOnce(chat string, data []byte, mime, caption string, video bool) error {
	kind := "image"
	if video {
		kind = "video"
	}
	fmt.Printf("[viewonce:%s] %s %s cap=%s\n", kind, humanBytes(int64(len(data))), emptyAs(mime, "auto"), quote(caption))
	return nil
}

func (t *testSender) SendPoll(chat, question string, options []string) error {
	fmt.Printf("[poll] %s\n", quote(question))
	for _, o := range options {
		fmt.Printf("  ▢ %s\n", o)
	}
	return nil
}

func (t *testSender) SelfJID() string { return "0@s.whatsapp.net" }

func (t *testSender) Block(jid string, block bool) error {
	verb := "block"
	if !block {
		verb = "unblock"
	}
	fmt.Printf("[%s] %s\n", verb, jid)
	return nil
}

func (t *testSender) JoinGroup(link string) (string, error) {
	fmt.Printf("[join] %s\n", link)
	return "120363000000000000@g.us", nil
}

func (t *testSender) LeaveGroup(jid string) error {
	fmt.Printf("[leave] %s\n", jid)
	return nil
}

func (t *testSender) CreateGroup(name string, members []string) (string, error) {
	fmt.Printf("[creategroup] %q members=%v\n", name, members)
	return "120363000000000001@g.us", nil
}

func (t *testSender) ProfilePicture(jid string) ([]byte, error) {
	fmt.Printf("[pp] %s\n", jid)
	return []byte("fake-jpeg"), nil
}

func (t *testSender) SetBio(text string) error {
	fmt.Printf("[bio] %s\n", text)
	return nil
}

func (t *testSender) MarkRead(chat, sender, id string, ts time.Time) error {
	fmt.Printf("[read] chat=%s sender=%s id=%s\n", chat, sender, id)
	return nil
}

func (t *testSender) GroupInviteLink(groupJID string) (string, error) {
	fmt.Printf("[invite] %s\n", groupJID)
	return "https://chat.whatsapp.com/TESTINVITE", nil
}

func (t *testSender) CreateChannel(name, desc string) (string, error) {
	fmt.Printf("[channel] %q desc=%q\n", name, desc)
	return "120363000000000002@newsletter", nil
}

func (t *testSender) GroupParticipants(groupJID, action string, users ...string) (ok, failed []string, err error) {
	fmt.Printf("[%s] %s %v\n", action, groupJID, users)
	return users, nil, nil
}

func (t *testSender) GroupMembers(groupJID string) ([]plugin.GroupMember, error) {
	fmt.Printf("[members] %s\n", groupJID)
	return []plugin.GroupMember{
		{Number: "628111111111", Admin: true, Super: true},
		{Number: "628222222222", Admin: true},
		{Number: "628333333333"},
	}, nil
}

func (t *testSender) SetGroupName(groupJID, name string) error {
	fmt.Printf("[setname] %s %q\n", groupJID, name)
	return nil
}

func (t *testSender) SetGroupDescription(groupJID, desc string) error {
	fmt.Printf("[setdesc] %s %q\n", groupJID, desc)
	return nil
}

func (t *testSender) SetGroupAnnounce(groupJID string, on bool) error {
	fmt.Printf("[announce=%v] %s\n", on, groupJID)
	return nil
}

func (t *testSender) SetGroupLocked(groupJID string, on bool) error {
	fmt.Printf("[locked=%v] %s\n", on, groupJID)
	return nil
}

func (t *testSender) SendMention(chat, text string, mentions []string) error {
	fmt.Printf("[mention] %s %v\n%s\n", chat, mentions, text)
	return nil
}

func (t *testSender) Fetch(rawurl string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawurl, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36")
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http %d dari %s", resp.StatusCode, rawurl)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 96*1024*1024))
}

func humanBytes(n int64) string {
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

func quote(s string) string {
	if s == "" {
		return "`-`"
	}
	s = strings.ReplaceAll(s, "\n", " ⏎ ")
	if len(s) > 2000 {
		s = s[:2000] + "…"
	}
	return "`" + s + "`"
}

func emptyAs(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
