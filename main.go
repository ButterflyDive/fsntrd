// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"github.com/KasumiYuku/Aurorix/lib/bot"

	_ "github.com/KasumiYuku/Aurorix/plugins/bind"
	_ "github.com/KasumiYuku/Aurorix/plugins/echo"
	_ "github.com/KasumiYuku/Aurorix/plugins/imagegen"
	_ "github.com/KasumiYuku/Aurorix/plugins/uptime"
)

func main() {
	bot.Run()
}
