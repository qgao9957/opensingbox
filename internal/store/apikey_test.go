package store

import (
	"strings"
	"testing"
	"time"
)

func TestNewAPIKey(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())

	_, k, token, err := NewAPIKey("HA 自动化", "ops", 0, nil, nil)
	if err != nil {
		t.Fatalf("创建失败：%v", err)
	}
	if !strings.HasPrefix(token, "obx_") || len(token) != 4+32 {
		t.Fatalf("token 形状不对：%q", token)
	}
	if k.Prefix != token[:12] {
		t.Fatalf("前缀不对：%s vs %s", k.Prefix, token[:12])
	}
	if k.ExpireAt != "" {
		t.Fatalf("永不过期的 key 不该有 ExpireAt：%q", k.ExpireAt)
	}
	if !k.Enabled {
		t.Fatal("新建的 key 应该默认启用")
	}

	ks := LoadAPIKeys()
	got, ok := ks.Verify(token)
	if !ok || got.ID != k.ID {
		t.Fatalf("校验没过：%+v ok=%v", got, ok)
	}
	if _, ok := ks.Verify("obx_deadbeef"); ok {
		t.Fatal("随便编的 token 不该通过")
	}

	// 名字重复要报错
	if _, _, _, err := NewAPIKey("HA 自动化", "read", 0, nil, nil); err == nil {
		t.Fatal("重名应该报错")
	}
	// 空名字要报错
	if _, _, _, err := NewAPIKey("   ", "read", 0, nil, nil); err == nil {
		t.Fatal("空名字应该报错")
	}

	// 停用后校验失败
	ks.Toggle(k.ID)
	if err := SaveAPIKeys(ks); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadAPIKeys().Verify(token); ok {
		t.Fatal("停用的 key 不该通过校验")
	}
	// 再启用又能用
	ks.Toggle(k.ID)
	ks.Touch(k.ID)
	_ = SaveAPIKeys(ks)
	if got, ok := LoadAPIKeys().Verify(token); !ok || got.Uses != 1 || got.LastUsed == "" {
		t.Fatalf("启用后应该可用并记录使用：%+v", got)
	}

	// 删除
	ks = LoadAPIKeys()
	if !ks.Remove(k.ID) {
		t.Fatal("删除失败")
	}
	if ks.Remove("nope") {
		t.Fatal("删不存在的 ID 不该返回 true")
	}
	if err := SaveAPIKeys(ks); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadAPIKeys().Verify(token); ok {
		t.Fatal("删掉之后不该还能用")
	}
}

func TestAPIKeyGroupAndExpire(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())

	if g := GroupBy("ops"); g.Label != "运维" {
		t.Fatalf("权限组解析不对：%+v", g)
	}
	if g := GroupBy("乱写"); g.Name != "read" {
		t.Fatalf("未知权限组应该回落到只读：%+v", g)
	}
	if !KeyCan("ops", ScopeControl) || KeyCan("read", ScopeControl) {
		t.Fatal("ops 该能控制、read 不该")
	}
	if !KeyCan("admin", ScopeConfig) || KeyCan("ops", ScopeConfig) {
		t.Fatal("只有 admin 能改配置")
	}

	// 1 天有效期：现在能用，过了到期时间就不能用
	_, _, token, err := NewAPIKey("临时", "read", 1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ks := LoadAPIKeys()
	k, ok := ks.Verify(token)
	if !ok {
		t.Fatal("刚建的 key 应该能用")
	}
	if k.Expired(time.Now()) {
		t.Fatal("还没到期")
	}
	if !k.Expired(time.Now().Add(48 * time.Hour)) {
		t.Fatal("两天后应该算过期")
	}
}

func TestRevealAndRegen(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OPENSINGBOX_ROOT", root)
	ks, k, token, err := NewAPIKey("回显用例", "read", 30, nil, nil)
	if err != nil {
		t.Fatalf("建 Key 失败：%v", err)
	}
	if k.Enc == "" {
		t.Fatal("没有写入可回显的密文")
	}
	got, err := ks.RevealKey(k.ID)
	if err != nil || got != token {
		t.Fatalf("回显不一致：%v %q != %q", err, got, token)
	}
	fresh := LoadAPIKeys()
	nt, err := fresh.RegenKey(k.ID)
	if err != nil {
		t.Fatalf("重发失败：%v", err)
	}
	if nt == token {
		t.Fatal("重发后 token 没变")
	}
	if _, ok := fresh.Verify(token); ok {
		t.Fatal("旧 token 还能用")
	}
	if _, ok := fresh.Verify(nt); !ok {
		t.Fatal("新 token 不能用")
	}
	// 老 Key（没有 Enc）回显要给出明确错误
	fresh.Keys[0].Enc = ""
	if _, err := fresh.RevealKey(k.ID); err == nil {
		t.Fatal("没有密文却回显成功")
	}
}
