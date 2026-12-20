// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package context

import (
	"time"

	"github.com/KasumiYuku/Aurorix/lib/api"
)

// ScheduleContext 定时任务回调上下文 (无关联用户消息, 发送需主动推送)
type ScheduleContext struct {
	*Context
	JobId   string
	FiredAt time.Time
}

func (ctx *ScheduleContext) Init(client *api.BotAPI) {
	ctx.Context = &Context{}
	ctx.Context.Init("", "", client)
	ctx.FiredAt = time.Now()
}
