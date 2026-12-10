package handler

import (
	"regexp"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/FlanChanXwO/alonabot-plugin-rollpig/internal/rollpig"
)

const commandName = "今日小猪"

var aliases = []string{"抽小猪", "我的小猪", "rollpig", "pig", "猪咪", "猪", "🐖", "🐷", "㊗️"}

// Register 先登记菜单命令和别名，再登记不带命令前缀的正则入口；两条路由共用 daily。
func Register(p *sdk.Plugin, daily *rollpig.Daily) {
	command := p.Command(commandName).Permission(permission.Anyone).Menu().Description("抽取今日小猪，查看专属插画和性格解析")
	for _, alias := range aliases {
		command.Alias(alias)
	}
	command.Handle(func(c *sdk.CommandContext, _ struct {
		Tail *message.Chain `arg:"tail"`
	}) error {
		return replyDaily(c, daily)
	})

	p.Regex(edgePattern()).ID("rollpig.wake-free").Permission(permission.Anyone).
		Rule(allowWakeFree).Handle(func(c *sdk.RegexContext) error {
		return replyDaily(c, daily)
	})
}

// edgePattern 从同一组命令名和别名生成正则，只匹配普通消息的首尾。
func edgePattern() string {
	words := []string{regexp.QuoteMeta(commandName)}
	for _, name := range aliases {
		words = append(words, regexp.QuoteMeta(name))
	}
	edge := "(?:" + strings.Join(words, "|") + ")"
	return "(?i)(?:^" + edge + "|" + edge + "$)"
}

// allowWakeFree 跳过已消费的命令。仅在启用免唤醒或直接对机器人发送完整触发词时放行。
func allowWakeFree(c *sdk.RuleContext) (bool, error) {
	if c.CommandConsumed() {
		return false, nil
	}
	text := strings.TrimSpace(c.Text())
	exact := strings.EqualFold(text, commandName) || slices.ContainsFunc(aliases, func(name string) bool { return strings.EqualFold(text, name) })
	addressed := c.IsPrivate()
	if payload, ok := c.Event().Payload.(*message.CreatedPayload); ok {
		addressed = addressed || payload.ToMe
	}
	return c.Config().Bool("wake_free_trigger") || addressed && exact, nil
}
