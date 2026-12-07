package owner

import (
	"time"

	"wa-go/internal/human"
	"wa-go/internal/plugin"
	"wa-go/internal/state"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "botafk",
		Alias:       []string{"afk", "afkbot"},
		Description: "mode afk bot",
		Usage:       "botafk [alasan]",
		OwnerOnly:   true,
		Cooldown:    3,
	}, afkHandler)
}

func afkHandler(c *plugin.Ctx) error {
	if prev, active := state.AFKActive(); active {
		state.SetAFK(false, "")
		return tulis(c, "✅ bot online lagi · afk "+human.Duration(time.Since(prev.Since)))
	}
	reason := c.Text
	if reason == "" {
		reason = "lagi istirahat"
	}
	state.SetAFK(true, reason)
	return tulis(c, "💤 bot afk — "+reason+"\nuser lain cuma dapat pesan ini · owner tetap bisa command")
}
