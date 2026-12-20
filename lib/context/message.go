// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
package context

import (
	"github.com/KasumiYuku/Aurorix/lib/api"
	"github.com/KasumiYuku/Aurorix/lib/message"
	"github.com/KasumiYuku/Aurorix/lib/structers"
)

type MessageContext struct {
	*Context
	message.UserMessage
	Raw    string
	Parsed any

	Mentions        []structers.Mention
	Quote           *structers.Quote
	Emojis          []string
	AttachmentTypes []string
	AvatarURL       string
	// Username 说话人昵称; 平台只在部分事件里给, 空串表示没给。
	Username string
}

func (ctx *MessageContext) Init(messageId, eventId string, client *api.BotAPI) {
	ctx.Context = &Context{}
	ctx.Context.Init(messageId, eventId, client)
}
