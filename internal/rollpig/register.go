// Package rollpig 管理每日抽取、受管记录与静态小猪卡片。
package rollpig

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/kv"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/permission"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

//go:embed resource/pig.json cards/*.png
var assets embed.FS

var triggers = []string{"今日小猪", "抽小猪", "我的小猪", "rollpig", "pig", "猪咪", "猪", "🐖", "🐷", "㊗️"}

// Pig 保存上游小猪库中的名称、描述与性格解析。
type Pig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Analysis    string `json:"analysis"`
}

type dailyRecord struct {
	Day string `json:"day"` // 以本次会话配置的时区计算日期。
	Pig Pig    `json:"pig"`
}

type drawing struct {
	mu   sync.Mutex // 保证同一进程中的首次读取与写入不会被并发抽取穿插。
	pigs []Pig
}

// Register 登记当前插件的事件、命令与独立实例状态。
func Register(p *sdk.Plugin) {
	d := &drawing{}
	p.OnStart(func(ctx context.Context) error {
		raw, err := assets.ReadFile("resource/pig.json")
		if err != nil {
			return fmt.Errorf("read pig catalog: %w", err)
		}
		if err := json.Unmarshal(raw, &d.pigs); err != nil {
			return fmt.Errorf("decode pig catalog: %w", err)
		}
		return nil
	})
	command := p.Command(triggers[0]).Permission(permission.Anyone).Menu().Description("Draw your daily pig").Args("tail").Optional("tail")
	for _, alias := range triggers[1:] {
		command.Alias(alias)
	}
	command.Handle(d.command)
	words := make([]string, len(triggers))
	for i, trigger := range triggers {
		words[i] = regexp.QuoteMeta(trigger)
	}
	edge := "(?:" + strings.Join(words, "|") + ")"
	p.Regex("(?i)(?:^" + edge + "|" + edge + "$)").ID("rollpig.wake-free").Permission(permission.Anyone).Rule(func(c *sdk.RuleContext) (bool, error) {
		if c.CommandConsumed() {
			return false, nil
		}
		text := strings.TrimSpace(c.Text())
		exact := slices.ContainsFunc(triggers, func(trigger string) bool { return strings.EqualFold(text, trigger) })
		addressed := c.IsPrivate()
		if payload, ok := c.Event().Payload.(*message.CreatedPayload); ok {
			addressed = addressed || payload.ToMe
		}
		return c.Config().Bool("wake_free_trigger") || addressed && exact, nil
	}).Handle(func(c *sdk.RegexContext) error { return d.send(c) })
}

// drawContext 限定命令与正则消息抽取使用的 SDK 能力。
type drawContext interface {
	context.Context
	Event() *message.Event
	Config() config.Values
	IsGroup() bool
	T(string, ...any) string
	Reply(string, ...message.Segment) error
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

func (d *drawing) send(c drawContext) error {
	// 1. 从原消息中提取目标，排除作为命令唤醒用途的机器人自身。
	event := c.Event()
	target := event.Actor.ExternalUserID
	if c.Config().Bool("at_view_pig") {
		var mentioned []string
		for _, segment := range event.Payload.(*message.CreatedPayload).Chain {
			mention, ok := segment.(message.MentionSegment)
			if ok && mention.ExternalUserID != event.AccountID {
				mentioned = append(mentioned, mention.ExternalUserID)
			}
		}
		if len(mentioned) > 1 {
			return c.Reply(c.T("rollpig.multiple"))
		}
		if len(mentioned) == 1 {
			target = mentioned[0]
			protected := c.Config().Strings("protected_users")
			if slices.Contains(protected, target) || slices.Contains(protected, message.UID(event.AdapterID, target)) {
				return c.Reply(c.T("rollpig.protected"))
			}
		}
	}
	location, err := time.LoadLocation(c.Config().String("timezone"))
	if err != nil {
		return fmt.Errorf("load daily reset timezone: %w", err)
	}
	// 2. 同一平台用户跨会话共享当天结果，发送前提交受管记录。
	pig, err := d.draw(c, message.UID(event.AdapterID, target), time.Now().In(location).Format(time.DateOnly))
	if err != nil {
		return err
	}
	card, err := assets.ReadFile("cards/" + pig.ID + ".png")
	if err != nil {
		return fmt.Errorf("read pig card %q: %w", pig.ID, err)
	}
	// 3. 内联发送随包提供的卡片，运行期间无需渲染或产生临时文件。
	chain := message.Chain{}
	if c.IsGroup() && c.Config().Bool("at_reply_user") {
		chain = append(chain, message.Mention(target), message.Text(" "))
	}
	chain = append(chain, message.Text(c.T("rollpig.prefix")), message.Image(message.MediaSource{InlineBase64: base64.StdEncoding.EncodeToString(card)}))
	_, err = c.Send(chain)
	return err
}

func (d *drawing) draw(ctx context.Context, user, day string) (Pig, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	key := "daily/" + user
	raw, exists, err := kv.Get(ctx, key)
	if err != nil {
		return Pig{}, fmt.Errorf("read daily pig: %w", err)
	}
	if exists {
		var record dailyRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return Pig{}, fmt.Errorf("decode daily pig: %w", err)
		}
		if record.Day == day {
			return record.Pig, nil
		}
	}
	pig := d.pigs[rand.IntN(len(d.pigs))]
	raw, err = json.Marshal(dailyRecord{Day: day, Pig: pig})
	if err != nil {
		return Pig{}, fmt.Errorf("encode daily pig: %w", err)
	}
	if err := kv.Set(ctx, key, raw); err != nil {
		return Pig{}, fmt.Errorf("save daily pig: %w", err)
	}
	return pig, nil
}

func (d *drawing) command(c *sdk.CommandContext, _ message.Chain) error { return d.send(c) }
