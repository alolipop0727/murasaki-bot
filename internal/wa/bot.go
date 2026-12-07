package wa

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"wa-go/internal/plugin"
)

// Bot nyambungin registry plugin ke WhatsApp beneran. Dia implement
// plugin.Sender, jadi plugin nggak pegang object whatsmeow langsung.
type Bot struct {
	Client    *whatsmeow.Client
	MaxBytes  int64
	UserAgent string
	http      *http.Client

	// cache info grup buat cek admin; tanpa ini tiap pesan nembak server
	gmu    sync.Mutex
	gcache map[string]groupCacheEntry
}

type groupCacheEntry struct {
	info *types.GroupInfo
	at   time.Time
}

// groupCacheTTL — umur cache info grup. Admin jarang berubah, 1 menit cukup
// segar buat gate per pesan.
const groupCacheTTL = time.Minute

func NewBot(client *whatsmeow.Client, maxDownloadMB int) *Bot {
	if maxDownloadMB <= 0 {
		maxDownloadMB = 96
	}
	return &Bot{
		Client:    client,
		MaxBytes:  int64(maxDownloadMB) * 1024 * 1024,
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36",
		http:      &http.Client{Timeout: 3 * time.Minute},
		gcache:    map[string]groupCacheEntry{},
	}
}

func (b *Bot) send(to string, msg *waE2E.Message) error {
	jid, err := types.ParseJID(to)
	if err != nil {
		return fmt.Errorf("jid %q: %w", to, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	_, err = b.Client.SendMessage(ctx, jid, msg)
	return err
}

func (b *Bot) SendText(chat, text string) error {
	return b.send(chat, &waE2E.Message{Conversation: proto.String(text)})
}

func (b *Bot) upload(ctx context.Context, data []byte, kind whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	resp, err := b.Client.Upload(ctx, data, kind)
	if err != nil {
		return resp, fmt.Errorf("upload: %w", err)
	}
	return resp, nil
}

func imageProto(up whatsmeow.UploadResponse, mime, caption string, thumb []byte, w, h uint32) *waE2E.ImageMessage {
	msg := &waE2E.ImageMessage{
		URL:           proto.String(up.URL),
		DirectPath:    proto.String(up.DirectPath),
		Mimetype:      proto.String(mime),
		Caption:       proto.String(caption),
		FileSHA256:    up.FileSHA256,
		FileEncSHA256: up.FileEncSHA256,
		FileLength:    proto.Uint64(up.FileLength),
		MediaKey:      up.MediaKey,
	}
	if len(thumb) > 0 {
		msg.JPEGThumbnail = thumb
	}
	if w > 0 && h > 0 {
		msg.Width = proto.Uint32(w)
		msg.Height = proto.Uint32(h)
	}
	return msg
}

func videoProto(up whatsmeow.UploadResponse, mime, caption string, thumb []byte, w, h, seconds uint32) *waE2E.VideoMessage {
	msg := &waE2E.VideoMessage{
		URL:           proto.String(up.URL),
		DirectPath:    proto.String(up.DirectPath),
		Mimetype:      proto.String(mime),
		Caption:       proto.String(caption),
		FileSHA256:    up.FileSHA256,
		FileEncSHA256: up.FileEncSHA256,
		FileLength:    proto.Uint64(up.FileLength),
		MediaKey:      up.MediaKey,
	}
	if len(thumb) > 0 {
		msg.JPEGThumbnail = thumb
	}
	if w > 0 && h > 0 {
		msg.Width = proto.Uint32(w)
		msg.Height = proto.Uint32(h)
	}
	if seconds > 0 {
		msg.Seconds = proto.Uint32(seconds)
	}
	return msg
}

func (b *Bot) SendImage(chat string, data []byte, mime, caption string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	up, err := b.upload(ctx, data, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	if mime == "" {
		mime = http.DetectContentType(data)
	}
	thumb, w, h := thumbImage(data)
	return b.send(chat, &waE2E.Message{ImageMessage: imageProto(up, mime, caption, thumb, w, h)})
}

func (b *Bot) SendVideo(chat string, data []byte, mime, caption string, seconds uint32) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	up, err := b.upload(ctx, data, whatsmeow.MediaVideo)
	if err != nil {
		return err
	}
	if mime == "" {
		mime = "video/mp4"
	}
	thumb, dur, w, h := videoMeta(data)
	if seconds == 0 {
		seconds = dur
	}
	return b.send(chat, &waE2E.Message{VideoMessage: videoProto(up, mime, caption, thumb, w, h, seconds)})
}

func (b *Bot) SendAudio(chat string, data []byte, mime string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	up, err := b.upload(ctx, data, whatsmeow.MediaAudio)
	if err != nil {
		return err
	}
	if mime == "" {
		mime = "audio/mpeg"
	}
	return b.send(chat, &waE2E.Message{AudioMessage: &waE2E.AudioMessage{
		URL:           proto.String(up.URL),
		DirectPath:    proto.String(up.DirectPath),
		Mimetype:      proto.String(mime),
		FileSHA256:    up.FileSHA256,
		FileEncSHA256: up.FileEncSHA256,
		FileLength:    proto.Uint64(up.FileLength),
		MediaKey:      up.MediaKey,
		PTT:           proto.Bool(false),
	}})
}

func (b *Bot) SendDocument(chat, filename, mime, caption string, data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	up, err := b.upload(ctx, data, whatsmeow.MediaDocument)
	if err != nil {
		return err
	}
	if mime == "" {
		mime = "application/octet-stream"
	}
	if filename == "" {
		filename = "file"
	}
	return b.send(chat, &waE2E.Message{DocumentMessage: &waE2E.DocumentMessage{
		URL:           proto.String(up.URL),
		DirectPath:    proto.String(up.DirectPath),
		Mimetype:      proto.String(mime),
		Title:         proto.String(filename),
		FileName:      proto.String(filename),
		Caption:       proto.String(caption),
		FileSHA256:    up.FileSHA256,
		FileEncSHA256: up.FileEncSHA256,
		FileLength:    proto.Uint64(up.FileLength),
		MediaKey:      up.MediaKey,
	}})
}

// SendAlbum — banyak gambar/video jadi SATU album, bukan N pesan lepas.
//
// Protokolnya (lihat proto waE2E): kirim dulu `AlbumMessage` yang cuma
// mendeklarasikan jumlah item, terus tiap media dikirim terpisah dengan
// MessageContextInfo.MessageAssociation = MEDIA_ALBUM dan ParentMessageKey
// yang nunjuk ke ID pesan album tadi. Client WhatsApp yang ngegabung.
//
// Semua media di-upload dulu sebelum album dibuka: kalau ada yang gagal,
// albumnya nggak jadi kebentuk setengah-setengah.
func (b *Bot) SendAlbum(chat string, items []plugin.AlbumItem) error {
	if len(items) == 0 {
		return nil
	}
	if len(items) == 1 {
		it := items[0]
		if it.Kind == "video" {
			return b.SendVideo(chat, it.Data, it.Mime, it.Caption, 0)
		}
		return b.SendImage(chat, it.Data, it.Mime, it.Caption)
	}

	jid, err := types.ParseJID(chat)
	if err != nil {
		return fmt.Errorf("jid %q: %w", chat, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	type child struct {
		item plugin.AlbumItem
		up   whatsmeow.UploadResponse
		kind whatsmeow.MediaType
	}
	children := make([]child, 0, len(items))
	var images, videos uint32
	for _, it := range items {
		kind := whatsmeow.MediaImage
		if it.Kind == "video" {
			kind = whatsmeow.MediaVideo
			videos++
		} else {
			images++
		}
		up, err := b.upload(ctx, it.Data, kind)
		if err != nil {
			return fmt.Errorf("upload item album: %w", err)
		}
		children = append(children, child{item: it, up: up, kind: kind})
	}

	parent, err := b.Client.SendMessage(ctx, jid, &waE2E.Message{
		AlbumMessage: &waE2E.AlbumMessage{
			ExpectedImageCount: proto.Uint32(images),
			ExpectedVideoCount: proto.Uint32(videos),
		},
	})
	if err != nil {
		return fmt.Errorf("album parent: %w", err)
	}

	parentKey := &waCommon.MessageKey{
		RemoteJID: proto.String(chat),
		FromMe:    proto.Bool(true),
		ID:        proto.String(string(parent.ID)),
	}
	if jid.Server == types.GroupServer && b.Client.Store.ID != nil {
		parentKey.Participant = proto.String(b.Client.Store.ID.ToNonAD().String())
	}

	var firstErr error
	for i, c := range children {
		assoc := &waE2E.MessageContextInfo{
			MessageAssociation: &waE2E.MessageAssociation{
				AssociationType:  waE2E.MessageAssociation_MEDIA_ALBUM.Enum(),
				ParentMessageKey: parentKey,
				MessageIndex:     proto.Int32(int32(i)),
			},
		}
		mime := c.item.Mime
		var msg *waE2E.Message
		if c.kind == whatsmeow.MediaVideo {
			if mime == "" {
				mime = "video/mp4"
			}
			thumb, dur, w, h := videoMeta(c.item.Data)
			msg = &waE2E.Message{
				MessageContextInfo: assoc,
				VideoMessage:       videoProto(c.up, mime, c.item.Caption, thumb, w, h, dur),
			}
		} else {
			if mime == "" {
				mime = http.DetectContentType(c.item.Data)
			}
			thumb, w, h := thumbImage(c.item.Data)
			msg = &waE2E.Message{
				MessageContextInfo: assoc,
				ImageMessage:       imageProto(c.up, mime, c.item.Caption, thumb, w, h),
			}
		}
		if _, err := b.Client.SendMessage(ctx, jid, msg); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("album item %d/%d: %w", i+1, len(children), err)
		}
	}
	return firstErr
}

// SendViewOnce — media sekali lihat. Protokolnya: media dibungkus
// ViewOnceMessageV2 (FutureProofMessage) DAN flag viewOnce di dalam media-nya.
// Client yang lebih lama masih baca field 37 (viewOnceMessage), makanya yang
// dikirim V2 — WhatsApp modern nolak bentuk lama.
func (b *Bot) SendViewOnce(chat string, data []byte, mime, caption string, video bool) error {
	if len(data) == 0 {
		return errors.New("data kosong")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	kind := whatsmeow.MediaImage
	if video {
		kind = whatsmeow.MediaVideo
	}
	up, err := b.upload(ctx, data, kind)
	if err != nil {
		return err
	}

	inner := &waE2E.Message{}
	if video {
		if mime == "" {
			mime = "video/mp4"
		}
		thumb, dur, w, h := videoMeta(data)
		inner.VideoMessage = videoProto(up, mime, caption, thumb, w, h, dur)
		inner.VideoMessage.ViewOnce = proto.Bool(true)
	} else {
		if mime == "" {
			mime = http.DetectContentType(data)
		}
		thumb, w, h := thumbImage(data)
		inner.ImageMessage = imageProto(up, mime, caption, thumb, w, h)
		inner.ImageMessage.ViewOnce = proto.Bool(true)
	}
	return b.send(chat, &waE2E.Message{
		ViewOnceMessageV2: &waE2E.FutureProofMessage{Message: inner},
	})
}

// SendPoll — jajak pendapat. Satu-satunya UI "tombol" yang masih dirender
// WhatsApp buat akun biasa: opsi bisa diketuk, hasilnya kelihatan semua.
func (b *Bot) SendPoll(chat, question string, options []string) error {
	if len(options) < 2 {
		return errors.New("poll butuh minimal 2 opsi")
	}
	if len(options) > 12 {
		options = options[:12]
	}
	msg := b.Client.BuildPollCreation(question, options, 1)
	return b.send(chat, msg)
}

// Fetch — unduh media eksternal (hasil scraper) dengan batas ukuran.
func (b *Bot) Fetch(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", b.UserAgent)
	req.Header.Set("Accept", "*/*")
	resp, err := b.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return nil, fmt.Errorf("http %d dari %s", resp.StatusCode, url)
	}
	limited := io.LimitReader(resp.Body, b.MaxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > b.MaxBytes {
		return nil, errors.New("file kebesaran buat batas unduh")
	}
	return data, nil
}

// SelfJID — identitas bot sendiri dalam bentuk PN tanpa device suffix.
func (b *Bot) SelfJID() string {
	if b.Client.Store == nil || b.Client.Store.ID == nil {
		return ""
	}
	return b.Client.Store.ID.ToNonAD().String()
}

// Block — blokir/buka blokir nomor. whatsmeow butuh dhash buat sinkron daftar
// blok; string kosong = server yang hitung.
func (b *Bot) Block(jid string, block bool) error {
	target, err := types.ParseJID(jid)
	if err != nil {
		return fmt.Errorf("jid %q: %w", jid, err)
	}
	action := events.BlocklistChangeActionBlock
	if !block {
		action = events.BlocklistChangeActionUnblock
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if _, err := b.Client.UpdateBlocklist(ctx, target, action, ""); err != nil {
		return err
	}
	return nil
}

// JoinGroup — terima undangan dari link atau kode. Kode diambil dari segmen
// terakhir URL, jadi link penuh maupun kode mentah dua-duanya jalan.
func (b *Bot) JoinGroup(link string) (string, error) {
	code := strings.TrimSpace(link)
	if i := strings.LastIndexAny(code, "/?"); i >= 0 {
		code = code[i+1:]
	}
	if code == "" {
		return "", errors.New("kode undangan kosong")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	jid, err := b.Client.JoinGroupWithLink(ctx, code)
	if err != nil {
		return "", err
	}
	return jid.String(), nil
}

// LeaveGroup — keluar dari grup, bikin grup kosong otomatis bubar.
func (b *Bot) LeaveGroup(jid string) error {
	target, err := types.ParseJID(jid)
	if err != nil {
		return fmt.Errorf("jid %q: %w", jid, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return b.Client.LeaveGroup(ctx, target)
}

// CreateGroup — bikin grup baru. Member = nomor telepon, dikonversi ke JID.
func (b *Bot) CreateGroup(name string, members []string) (string, error) {
	if strings.TrimSpace(name) == "" {
		return "", errors.New("nama grup kosong")
	}
	parts := make([]types.JID, 0, len(members))
	for _, m := range members {
		parts = append(parts, types.NewJID(m, types.DefaultUserServer))
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	info, err := b.Client.CreateGroup(ctx, whatsmeow.ReqCreateGroup{Name: name, Participants: parts})
	if err != nil {
		return "", err
	}
	return info.JID.String(), nil
}

// ProfilePicture — foto profil lawan bicara, diunduh langsung jadi byte.
func (b *Bot) ProfilePicture(jid string) ([]byte, error) {
	target, err := types.ParseJID(jid)
	if err != nil {
		return nil, fmt.Errorf("jid %q: %w", jid, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := b.Client.GetProfilePictureInfo(ctx, target, nil)
	if err != nil {
		return nil, err
	}
	if info == nil || info.URL == "" {
		return nil, errors.New("nomor ini nggak punya foto profil")
	}
	return b.Fetch(info.URL)
}

// SetBio — ganti status/bio WhatsApp bot.
func (b *Bot) SetBio(text string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return b.Client.SetStatusMessage(ctx, types.SetStatusInput{Text: proto.String(text)})
}

// IsGroupAdmin — true kalau salah satu nomor kandidat sender adalah admin
// grup. Info grup di-cache sebentar biar gate per pesan nggak jadi flood.
func (b *Bot) IsGroupAdmin(groupJID string, users ...string) bool {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return false
	}
	b.gmu.Lock()
	e, ok := b.gcache[groupJID]
	b.gmu.Unlock()
	if !ok || time.Since(e.at) > groupCacheTTL {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		info, ierr := b.Client.GetGroupInfo(ctx, g)
		cancel()
		if ierr != nil {
			fmt.Printf("[wa] info grup %s gagal: %v\n", groupJID, ierr)
			return false
		}
		e = groupCacheEntry{info: info, at: time.Now()}
		b.gmu.Lock()
		b.gcache[groupJID] = e
		b.gmu.Unlock()
	}
	want := map[string]bool{}
	for _, u := range users {
		if d := digits(u); d != "" {
			want[d] = true
		}
	}
	for _, p := range e.info.Participants {
		if !p.IsAdmin && !p.IsSuperAdmin {
			continue
		}
		if want[digits(p.JID.User)] || want[digits(p.PhoneNumber.User)] || want[digits(p.LID.User)] {
			return true
		}
	}
	return false
}

// MarkRead — tandai satu pesan sudah dibaca (dipakai `.baca`). Sender cuma
// punya digit, jadi JID dibentuk dari situ; chat grup tetap bisa karena
// whatsmeow yang merutekan receipt-nya.
func (b *Bot) MarkRead(chat, sender, id string, ts time.Time) error {
	chatJID, err := types.ParseJID(chat)
	if err != nil {
		return fmt.Errorf("jid chat %q: %w", chat, err)
	}
	senderJID := chatJID
	if sender != "" && sender != "0" {
		senderJID = types.NewJID(digits(sender), types.DefaultUserServer)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return b.Client.MarkRead(ctx, []types.MessageID{types.MessageID(id)}, ts, chatJID, senderJID)
}

// GroupInviteLink — link undangan grup; whatsmeow minta bot jadi member (dan
// admin buat reset link).
func (b *Bot) GroupInviteLink(groupJID string) (string, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return "", fmt.Errorf("jid grup %q: %w", groupJID, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return b.Client.GetGroupInviteLink(ctx, g, false)
}

// CreateChannel — bikin saluran/newsletter baru, balikin JID-nya.
func (b *Bot) CreateChannel(name, desc string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	md, err := b.Client.CreateNewsletter(ctx, whatsmeow.CreateNewsletterParams{Name: name, Description: desc})
	if err != nil {
		return "", err
	}
	return md.ID.String(), nil
}

// groupJID — parse JID grup sekali di satu tempat.
func groupJID(raw string) (types.JID, error) {
	j, err := types.ParseJID(raw)
	if err != nil {
		return types.EmptyJID, fmt.Errorf("jid grup %q: %w", raw, err)
	}
	if j.Server != types.GroupServer {
		return types.EmptyJID, fmt.Errorf("%q bukan grup", raw)
	}
	return j, nil
}

// GroupMembers — peserta grup dalam bentuk yang aman buat plugin: nomor
// digit, status admin. Nomor diambil dari PhoneNumber dulu, baru JID/LID,
// karena grup baru sering menyimpan LID.
func (b *Bot) GroupMembers(groupJIDStr string) ([]plugin.GroupMember, error) {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	info, err := b.Client.GetGroupInfo(ctx, g)
	if err != nil {
		return nil, err
	}
	out := make([]plugin.GroupMember, 0, len(info.Participants))
	for _, p := range info.Participants {
		num := firstDigits(p.PhoneNumber.User, p.JID.User, p.LID.User)
		out = append(out, plugin.GroupMember{Number: num, Admin: p.IsAdmin || p.IsSuperAdmin, Super: p.IsSuperAdmin})
	}
	return out, nil
}

// GroupParticipants — kick/add/promote/demote. Nomor target dipetakan dulu ke
// JID peserta yang beneran ada di grup (bisa LID), biar remove/promote nggak
// meleset di grup yang pakai LID.
func (b *Bot) GroupParticipants(groupJIDStr, action string, users ...string) (ok, failed []string, err error) {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return nil, nil, err
	}
	var change whatsmeow.ParticipantChange
	switch action {
	case "add":
		change = whatsmeow.ParticipantChangeAdd
	case "remove":
		change = whatsmeow.ParticipantChangeRemove
	case "promote":
		change = whatsmeow.ParticipantChangePromote
	case "demote":
		change = whatsmeow.ParticipantChangeDemote
	default:
		return nil, nil, fmt.Errorf("aksi grup %q nggak dikenal", action)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	info, _ := b.Client.GetGroupInfo(ctx, g)
	targets := make([]types.JID, 0, len(users))
	label := map[string]string{} // jid string -> nomor asal
	for _, u := range users {
		u = digits(u)
		if u == "" {
			continue
		}
		var pick types.JID
		if info != nil {
			for _, p := range info.Participants {
				if digits(p.PhoneNumber.User) == u || digits(p.JID.User) == u || digits(p.LID.User) == u {
					pick = p.JID
					break
				}
			}
		}
		if pick.IsEmpty() {
			pick = types.NewJID(u, types.DefaultUserServer)
		}
		targets = append(targets, pick)
		label[pick.String()] = u
	}
	if len(targets) == 0 {
		return nil, nil, errors.New("nggak ada nomor target")
	}
	res, err := b.Client.UpdateGroupParticipants(ctx, g, targets, change)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range res {
		num := label[p.JID.String()]
		if num == "" {
			num = firstDigits(p.PhoneNumber.User, p.JID.User, p.LID.User)
		}
		if p.Error != 0 {
			failed = append(failed, fmt.Sprintf("%s (%d)", num, p.Error))
		} else {
			ok = append(ok, num)
		}
	}
	return ok, failed, nil
}

func (b *Bot) SetGroupName(groupJIDStr, name string) error {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return b.Client.SetGroupName(ctx, g, name)
}

func (b *Bot) SetGroupDescription(groupJIDStr, desc string) error {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	return b.Client.SetGroupDescription(ctx, g, desc)
}

func (b *Bot) SetGroupAnnounce(groupJIDStr string, on bool) error {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return b.Client.SetGroupAnnounce(ctx, g, on)
}

func (b *Bot) SetGroupLocked(groupJIDStr string, on bool) error {
	g, err := groupJID(groupJIDStr)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return b.Client.SetGroupLocked(ctx, g, on)
}

// SendMention — teks biasa + daftar mention (JID nomor). Dipakai tagall/hidetag.
func (b *Bot) SendMention(chat, text string, mentions []string) error {
	msg := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: proto.String(text),
	}}
	if len(mentions) > 0 {
		jids := make([]string, 0, len(mentions))
		for _, m := range mentions {
			if d := digits(m); d != "" {
				jids = append(jids, types.NewJID(d, types.DefaultUserServer).String())
			}
		}
		msg.ExtendedTextMessage.ContextInfo = &waE2E.ContextInfo{MentionedJID: jids}
	}
	return b.send(chat, msg)
}

func firstDigits(vals ...string) string {
	for _, v := range vals {
		if d := digits(v); d != "" {
			return d
		}
	}
	return ""
}
