package owner

import (
	"os"
	"time"

	"wa-go/internal/plugin"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "restart",
		Alias:       []string{"reboot"},
		Description: "restart bot",
		Usage:       "restart",
		OwnerOnly:   true,
		Cooldown:    10,
	}, restartHandler)
}

// restartHandler — keluar dengan exit code 1; systemd (Restart=always) yang
// nyalain lagi. Delay dikit biar pesan balasan sempat terkirim.
func restartHandler(c *plugin.Ctx) error {
	if err := tulis(c, "🔄 restart…"); err != nil {
		return err
	}
	go func() {
		time.Sleep(700 * time.Millisecond)
		os.Exit(1)
	}()
	return nil
}
