package wa

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"

	"wa-go/internal/config"

	// driver sqlite pure-Go: daftarin nama "sqlite" tanpa cgo
	_ "modernc.org/sqlite"
)

// NewStore — container sqlstore di atas SQLite (driver modernc, tanpa cgo).
func NewStore(ctx context.Context, path, level string) (*sqlstore.Container, error) {
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	return sqlstore.New(ctx, "sqlite", dsn, waLog.Stdout("db", level, true))
}

// NewClient — pakai device tersimpan kalau ada; fresh=true berarti belum pernah login.
func NewClient(ctx context.Context, container *sqlstore.Container, level string) (cli *whatsmeow.Client, fresh bool, err error) {
	device, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("ambil device: %w", err)
	}
	fresh = device.ID == nil
	if fresh {
		device = container.NewDevice()
	}
	return whatsmeow.NewClient(device, waLog.Stdout("wa", level, true)), fresh, nil
}

// PairWithPhone — minta pairing code (login tanpa scan QR).
func PairWithPhone(ctx context.Context, cli *whatsmeow.Client, phone string) error {
	if err := cli.Connect(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	code, err := cli.PairPhone(ctx, strings.TrimSpace(phone), true, whatsmeow.PairClientChrome, "Chrome (Linux)")
	if err != nil {
		return fmt.Errorf("minta pairing code: %w", err)
	}
	fmt.Printf("\nPAIRING CODE: %s\n", code)
	fmt.Println("buka WhatsApp → Perangkat tertaut → Tautkan dengan nomor telepon, lalu masukkan kode di atas.")
	return waitLogin(ctx, cli, 3*time.Minute)
}

// LoginWithQR — tampilkan kode QR di terminal.
func LoginWithQR(ctx context.Context, cli *whatsmeow.Client) error {
	qr, err := cli.GetQRChannel(ctx)
	if err != nil {
		return fmt.Errorf("qr channel: %w", err)
	}
	if err := cli.Connect(); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	for item := range qr {
		switch item.Event {
		case "code":
			fmt.Printf("\nQR: %s\n(salin ke generator QR apa pun, atau pakai terminal yang render QR)\n", item.Code)
		case "success":
			fmt.Println("login berhasil, sesi disimpan.")
			return nil
		case "timeout":
			return fmt.Errorf("QR kedaluwarsa, jalanin ulang")
		case "error":
			return fmt.Errorf("qr error: %v", item.Error)
		}
	}
	return nil
}

func waitLogin(ctx context.Context, cli *whatsmeow.Client, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cli.IsLoggedIn() {
			time.Sleep(2 * time.Second) // biar sesi keburu ke-flush
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf("belum login setelah %s", timeout)
}

// Run — pasang handler, sambung, dan tunggu SIGINT/SIGTERM.
func Run(ctx context.Context, cli *whatsmeow.Client, d *Dispatcher) error {
	cli.AddEventHandler(func(raw any) {
		switch evt := raw.(type) {
		case *events.Connected:
			fmt.Println("[wa] tersambung")
		case *events.Disconnected:
			fmt.Println("[wa] terputus, nyoba nyambung lagi")
		case *events.LoggedOut:
			fmt.Println("[wa] sesi logout dari HP — hapus session db atau login ulang")
		case *events.Message:
			d.HandleEvent(evt)
		case *events.CallOffer:
			if config.Get().AntiCall {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				err := cli.RejectCall(ctx, evt.From, evt.CallID)
				cancel()
				if err != nil {
					fmt.Printf("[wa] tolak panggilan dari %s gagal: %v\n", evt.From, err)
				} else {
					fmt.Printf("[wa] tolak panggilan dari %s\n", evt.From)
				}
			}
		}
	})
	if cli.Store.ID == nil {
		return fmt.Errorf("belum login: jalanin dulu dengan -pair <nomor> atau -qr")
	}
	if !cli.IsConnected() {
		if err := cli.Connect(); err != nil {
			return fmt.Errorf("connect: %w", err)
		}
	}
	fmt.Println("[wa] jalan sebagai", cli.Store.ID.String())

	// WhatsApp nolak nampilin centang biru kalau akunnya matiin "laporan dibaca"
	// di privasi. MarkRead sendiri nggak error — receipt-nya cuma diturunin ke
	// read-self. Jadi setelannya diprint sekali di sini biar kelihatan.
	go func() {
		time.Sleep(3 * time.Second)
		ps := cli.GetPrivacySettings(context.Background())
		fmt.Printf("[wa] privasi readreceipts=%q\n", ps.ReadReceipts)
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-ctx.Done():
	}
	fmt.Println("[wa] matiin…")
	cli.Disconnect()
	return nil
}
