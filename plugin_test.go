package rollpig

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk/kv"
	"testing"
	"time"
)

// TestDailyPig 通过公开 New、真实 Core 和受管 KV 验证旧记录及跨会话每日结果。
func TestDailyPig(t *testing.T) {
	p := New()
	var session context.Context
	p.OnReady(func(ctx context.Context) error { session = context.WithoutCancel(ctx); return nil })
	h := plugintest.Start(t, plugintest.Plugin(p))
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
