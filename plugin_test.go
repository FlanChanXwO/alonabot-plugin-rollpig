package rollpig

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk/kv"
	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// TestDailyPig 通过公开 New、真实 Core 和受管 KV 验证旧记录及跨会话每日结果。
func TestDailyPig(t *testing.T) {
	p := New()
	var session context.Context
	p.OnReady(func(ctx context.Context) error { session = context.WithoutCancel(ctx); return nil })
	h := plugintest.New(t).Plugin(p).Start()
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	record := map[string]any{"day": time.Now().In(location).Format(time.DateOnly), "pig": map[string]string{"id": "human", "name": "人类", "description": "existing", "analysis": "saved"}}
	raw, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err = kv.Set(session, "daily/"+plugintest.AdapterID+":alice", raw); err != nil {
		t.Fatal(err)
	}
	user := plugintest.User{ID: "alice"}
	first := h.Text(plugintest.Private(user.ID), user, "/pig")
	second := h.Text(plugintest.Group("pigs"), user, "/今日小猪")
	if len(first.Sends) != 1 || len(second.Sends) != 1 || len(first.Sends[0].Media) != 1 || len(second.Sends[0].Media) != 1 || !bytes.Equal(first.Sends[0].Media[0].Data, second.Sends[0].Media[0].Data) {
		t.Fatalf("daily result: %+v / %+v", first, second)
	}
	saved, exists, err := kv.Get(session, "daily/"+plugintest.AdapterID+":alice")
	if err != nil || !exists || !bytes.Equal(saved, raw) {
		t.Fatalf("old record changed: %s, %v", saved, err)
	}
}

// TestTriggerRoutes 通过真实命令分发检查全部别名、可省略的消息尾部和免唤醒开关，防止双重发送。
func TestTriggerRoutes(t *testing.T) {
	user := plugintest.User{ID: "alice"}
	private, group := plugintest.Private(user.ID), plugintest.Group("pigs")
	p := New()
	h := plugintest.New(t).Plugin(p).Start()
	for _, alias := range []string{"今日小猪", "抽小猪", "我的小猪", "rollpig", "pig", "猪咪", "猪", "🐖", "🐷", "㊗️"} {
		t.Run(alias, func(t *testing.T) {
			requireCard(t, h.Text(group, user, "/"+alias))
		})
	}
	requireCard(t, h.Text(private, user, "/pig ignored tail"))
	requireCard(t, h.Text(private, user, "PIG"))
	for _, text := range []string{"pig", "pig near the start", "a pig in the middle"} {
		if got := h.Text(group, user, text); len(got.Sends) != 0 {
			t.Fatalf("unexpected group trigger %q: %d sends", text, len(got.Sends))
		}
	}

	enabled := New()
	wake := plugintest.New(t).Plugin(enabled).Config(enabled, `{"wake_free_trigger":true}`).Start()
	for _, text := range []string{"pig near the start", "ending with PIG", "/pig"} {
		requireCard(t, wake.Text(group, user, text))
	}
	if got := wake.Text(group, user, "a pig in the middle"); len(got.Sends) != 0 {
		t.Fatalf("matched a trigger away from either edge: %d sends", len(got.Sends))
	}
}

// TestMentionRules 验证提及查询复用被提及者当天的卡片，拒绝多目标与被保护用户。
func TestMentionRules(t *testing.T) {
	p := New()
	h := plugintest.New(t).Plugin(p).Config(p, `{"at_view_pig":true,"protected_users":["protected"]}`).Start()
	actor, target := plugintest.User{ID: "alice"}, plugintest.User{ID: "bob"}
	group := plugintest.Group("pigs")
	own := requireCard(t, h.Text(plugintest.Private(target.ID), target, "/pig"))
	other := requireCard(t, h.Message(group, actor, message.Chain{message.Text("/pig "), message.Mention(target.ID)}))
	if !bytes.Equal(own, other) {
		t.Fatal("mention lookup did not return the target's daily card")
	}
	for _, tc := range []struct {
		chain message.Chain
		want  string
	}{
		{message.Chain{message.Text("/pig "), message.Mention("protected")}, "你这只小猪，不许对主人不敬！"},
		{message.Chain{message.Text("/pig "), message.Mention("bob"), message.Mention("carol")}, "一次只能抽取一个小猪哦！"},
	} {
		got := h.Message(group, actor, tc.chain)
		if len(got.Sends) != 1 || len(got.Sends[0].Media) != 0 || got.Sends[0].Text() != tc.want {
			t.Fatalf("expected one text-only refusal %q; got %d sends", tc.want, len(got.Sends))
		}
	}
}

// requireCard 检查结果只发送一张 PNG，并返回实际发送的原始内容供测试对比。
func requireCard(t *testing.T, got plugintest.Result) []byte {
	t.Helper()
	if len(got.Sends) != 1 || len(got.Sends[0].Media) != 1 {
		t.Fatalf("expected one image in one send, got %d sends", len(got.Sends))
	}
	if !strings.Contains(got.Sends[0].Text(), "这是你的今日小猪：") {
		t.Fatalf("missing pig card caption in %q", got.Sends[0].Text())
	}
	data := got.Sends[0].Media[0].Data
	if !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("reply does not contain a PNG")
	}
	return data
}
