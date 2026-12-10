// Package handler 注册今日小猪的聊天入口并构造回复。
package handler

import (
	"context"
	"encoding/base64"
	"fmt"
	"slices"
	"time"
	_ "time/tzdata"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-rollpig/internal/rollpig"
)

// drawContext 限定命令与正则消息抽取使用的 SDK 能力。
type drawContext interface {
	context.Context
	Event() *message.Event
	Config() config.Values
	IsGroup() bool
	Reply(string, ...message.Segment) error
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// replyDaily 从当前事件选取目标用户，将其当天的卡片发送到当前会话。
//
// 查询多个用户或受保护用户时只发送提示；读写、配置、卡片或发送错误直接返回。
func replyDaily(c drawContext, daily *rollpig.Daily) error {
	// 1. 从原消息中提取目标，排除作为命令唤醒用途的机器人自身。
	event := c.Event()
	target, refusal := drawTarget(event, c.Config())
	if refusal != "" {
		return c.Reply(refusal)
	}
	location, err := time.LoadLocation(c.Config().String("timezone"))
	if err != nil {
		return fmt.Errorf("load daily reset timezone: %w", err)
	}

	// 2. 同一平台用户跨会话共享当天结果，发送前提交受管记录。
	pig, err := daily.Draw(c, message.UID(event.AdapterID, target), time.Now().In(location).Format(time.DateOnly))
	if err != nil {
		return err
	}
	card, err := rollpig.Card(pig.ID)
	if err != nil {
		return err
	}

	// 3. 内联发送随包提供的卡片，运行期间无需渲染或产生临时文件。
	chain := message.Chain{}
	if c.IsGroup() && c.Config().Bool("at_reply_user") {
		chain = append(chain, message.Mention(target), message.Text(" "))
	}
	chain = append(chain, message.Text("这是你的今日小猪："), message.Image(message.MediaSource{InlineBase64: base64.StdEncoding.EncodeToString(card)}))
	_, err = c.Send(chain)
	return err
}

// drawTarget 根据会话配置选取操作者或被提及者；机器人自身的 @ 不参与计数。
//
// 成功返回平台用户 ID 和空字符串。拒绝查询时返回空 ID 和已有的提示文案。
func drawTarget(event *message.Event, cfg config.Values) (string, string) {
	if !cfg.Bool("at_view_pig") {
		return event.Actor.ExternalUserID, ""
	}
	var mentioned []string
	for _, segment := range event.Payload.(*message.CreatedPayload).Chain {
		if mention, ok := segment.(message.MentionSegment); ok && mention.ExternalUserID != event.AccountID {
			mentioned = append(mentioned, mention.ExternalUserID)
		}
	}
	switch len(mentioned) {
	case 0:
		return event.Actor.ExternalUserID, ""
	case 1:
		target := mentioned[0]
		protected := cfg.Strings("protected_users")
		if slices.Contains(protected, target) || slices.Contains(protected, message.UID(event.AdapterID, target)) {
			return "", "你这只小猪，不许对主人不敬！"
		}
		return target, ""
	default:
		return "", "一次只能抽取一个小猪哦！"
	}
}
