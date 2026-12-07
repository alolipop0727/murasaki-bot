package owner

import (
	"wa-go/internal/plugin"
	"wa-go/internal/state"
)

func init() {
	plugin.RegisterIn("owner", plugin.Meta{
		Name:        "ban",
		Alias:       []string{"addban"},
		Description: "ban user dari bot",
		Usage:       "ban <nomor>",
		Example:     "ban 6281234567890",
		OwnerOnly:   true,
		Cooldown:    3,
	}, banHandler)
}

func banHandler(c *plugin.Ctx) error {
	num := targetNum(c)
	if !validNum(num) {
		return tulis(c, "pakai: "+c.Prefix+"ban 628xxx")
	}
	if isOwnerNum(num) {
		return tulis(c, "owner nggak bisa dibanned.")
	}
	if !state.Ban(num) {
		return tulis(c, num+" udah dibanned.")
	}
	return tulis(c, "🚫 "+num+" dibanned · total "+itoa(len(state.BanList())))
}
