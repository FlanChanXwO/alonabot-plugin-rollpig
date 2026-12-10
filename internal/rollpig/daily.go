// Package rollpig 管理每日抽取记录和随包分发的卡片。
package rollpig

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/AlonaBot/AlonaBot/sdk/kv"
)

//go:embed resource/pig.json cards/*.png
var assets embed.FS

// Pig 保存一次抽取的小猪资料；字段名同时用于图鉴和已有的每日记录。
type Pig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Analysis    string `json:"analysis"`
}

type dailyRecord struct {
	Day string `json:"day"` // 以本次会话配置的时区计算日期。
	// Pig 保留抽取时的完整快照，并非只保存图鉴 ID。
	Pig Pig `json:"pig"`
}

// Daily 在同一插件实例中共享图鉴，将同一用户并发的首次抽取合并为一个结果。
type Daily struct {
	mu   sync.Mutex // 保证同一进程中的首次读取与写入不会被并发抽取穿插。
	pigs []Pig
}

// Load 在插件启动时读取嵌入的图鉴。无法读取或解码时返回错误，中止启动。
func (d *Daily) Load(_ context.Context) error {
	raw, err := assets.ReadFile("resource/pig.json")
	if err != nil {
		return fmt.Errorf("read pig catalog: %w", err)
	}
	if err := json.Unmarshal(raw, &d.pigs); err != nil {
		return fmt.Errorf("decode pig catalog: %w", err)
	}
	return nil
}

// Card 按图鉴 ID 返回预生成的 PNG 字节；对应文件不存在时返回读取错误。
func Card(id string) ([]byte, error) {
	b, err := assets.ReadFile("cards/" + id + ".png")
	if err != nil {
		return nil, fmt.Errorf("read pig card %q: %w", id, err)
	}
	return b, nil
}

// Draw 按平台用户标识 user 和当地日期 day 读取或抽取小猪。
//
// 同一天返回已保存的资料；跨日先写入新记录。受管 KV 读写及 JSON 编解码错误向调用方返回。
func (d *Daily) Draw(ctx context.Context, user, day string) (Pig, error) {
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
