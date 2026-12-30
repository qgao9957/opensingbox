package store

// 面板 API Key：给脚本、外部工具（比如自建的监控、批量切换出口）用的访问凭证。
//
// 只存 token 的 sha256，明文只在创建的那一刻返回一次；文件里存前缀方便你在列表里
// 认出是哪一把。权限按「权限组」划分，组决定这把 key 能读、能操作还是能改配置。

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 权限作用域。
const (
	ScopeRead    = "read"    // 读接口（GET）
	ScopeControl = "control" // 控制类操作：启停内核、改模式、测速、断连接
	ScopeConfig  = "config"  // 改配置：设置、订阅、导入、密钥管理
)

// APIGroup 是一个权限组。
type APIGroup struct {
	Name   string   `json:"name"`
	Label  string   `json:"label"`
	Desc   string   `json:"desc"`
	Scopes []string `json:"scopes"`
}

// APIGroups 是内置的三档权限组。
func APIGroups() []APIGroup {
	return []APIGroup{
		{Name: "read", Label: "只读", Desc: "只能读取状态、节点、连接和统计，改不了任何东西。", Scopes: []string{ScopeRead}},
		{Name: "ops", Label: "运维", Desc: "可以读，也可以启停内核、切模式、测速、断开连接，但不能改配置。", Scopes: []string{ScopeRead, ScopeControl}},
		{Name: "admin", Label: "管理员", Desc: "全部权限，包括改设置、订阅、导入导出和管密钥；等同于面板密码。", Scopes: []string{ScopeRead, ScopeControl, ScopeConfig}},
	}
}

// GroupBy 按名字找权限组，找不到时回落到只读。
func GroupBy(name string) APIGroup {
	for _, g := range APIGroups() {
		if g.Name == strings.TrimSpace(name) {
			return g
		}
	}
	return APIGroups()[0]
}

// KeyCan 判断某个权限组是否拥有该作用域。
func KeyCan(group, scope string) bool {
	for _, s := range GroupBy(group).Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// APIKey 是一把访问密钥（不含明文）。
type APIKey struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Group    string `json:"group"`
	Hash     string `json:"hash"`
	Prefix   string `json:"prefix"`
	Created  string `json:"created"`
	LastUsed string `json:"last_used,omitempty"`
	ExpireAt string `json:"expire_at,omitempty"`
	Uses     int    `json:"uses"`
	Enabled  bool   `json:"enabled"`
}

// Expired 判断是否已过期（ExpireAt 为空表示永不过期）。
func (k APIKey) Expired(now time.Time) bool {
	if k.ExpireAt == "" {
		return false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", k.ExpireAt, now.Location())
	if err != nil {
		t, err = time.Parse(time.RFC3339, k.ExpireAt)
		if err != nil {
			return false
		}
	}
	return now.After(t)
}

// APIKeyStore 是 data/apikeys.json 的结构。
type APIKeyStore struct {
	Keys []APIKey `json:"keys"`
}

// APIKeyPath 是密钥的落盘位置。
func APIKeyPath() string { return filepath.Join(DataDir(), "apikeys.json") }

// LoadAPIKeys 读密钥表，文件不存在或坏了都当空表。
func LoadAPIKeys() APIKeyStore {
	var ks APIKeyStore
	b, err := os.ReadFile(APIKeyPath())
	if err != nil {
		return ks
	}
	if json.Unmarshal(b, &ks) != nil {
		return APIKeyStore{}
	}
	return ks
}

// SaveAPIKeys 写密钥表（原子替换）。
func SaveAPIKeys(ks APIKeyStore) error {
	b, err := json.MarshalIndent(ks, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return err
	}
	tmp := APIKeyPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, APIKeyPath())
}

// HashToken 是 token 的存储形式。
func HashToken(t string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(t)))
	return hex.EncodeToString(sum[:])
}

// NewAPIKey 生成一把新密钥，返回更新后的表、密钥记录和明文 token。
// days<=0 表示永不过期。
func NewAPIKey(name, group string, days int) (APIKeyStore, APIKey, string, error) {
	ks := LoadAPIKeys()
	name = strings.TrimSpace(name)
	if name == "" {
		return ks, APIKey{}, "", errors.New("先给这把密钥起个名字")
	}
	if len([]rune(name)) > 32 {
		return ks, APIKey{}, "", errors.New("名字太长（最多 32 个字）")
	}
	for _, k := range ks.Keys {
		if k.Name == name {
			return ks, APIKey{}, "", errors.New("已经有同名的密钥了")
		}
	}
	token := "obx_" + randHex(16)
	now := time.Now()
	k := APIKey{
		ID:      randHex(4),
		Name:    name,
		Group:   GroupBy(group).Name,
		Hash:    HashToken(token),
		Prefix:  token[:12],
		Created: now.Format("2006-01-02 15:04:05"),
		Enabled: true,
	}
	if days > 0 {
		k.ExpireAt = now.AddDate(0, 0, days).Format("2006-01-02 15:04:05")
	}
	ks.Keys = append(ks.Keys, k)
	if err := SaveAPIKeys(ks); err != nil {
		return ks, APIKey{}, "", err
	}
	return ks, k, token, nil
}

// Remove 删掉一把密钥。
func (ks *APIKeyStore) Remove(id string) bool {
	out := ks.Keys[:0]
	found := false
	for _, k := range ks.Keys {
		if k.ID == id {
			found = true
			continue
		}
		out = append(out, k)
	}
	ks.Keys = out
	return found
}

// Toggle 启用 / 停用一把密钥，返回切换后的记录。
func (ks *APIKeyStore) Toggle(id string) (APIKey, bool) {
	for i := range ks.Keys {
		if ks.Keys[i].ID == id {
			ks.Keys[i].Enabled = !ks.Keys[i].Enabled
			return ks.Keys[i], true
		}
	}
	return APIKey{}, false
}

// Verify 用明文 token 找对应的密钥：哈希要对得上、要启用、没过期。
func (ks APIKeyStore) Verify(token string) (APIKey, bool) {
	token = strings.TrimSpace(token)
	if token == "" {
		return APIKey{}, false
	}
	want := HashToken(token)
	now := time.Now()
	for _, k := range ks.Keys {
		if subtle.ConstantTimeCompare([]byte(k.Hash), []byte(want)) != 1 {
			continue
		}
		if !k.Enabled || k.Expired(now) {
			return k, false
		}
		return k, true
	}
	return APIKey{}, false
}

// Touch 记一次使用（最近使用时间 + 次数）。
func (ks *APIKeyStore) Touch(id string) {
	for i := range ks.Keys {
		if ks.Keys[i].ID == id {
			ks.Keys[i].Uses++
			ks.Keys[i].LastUsed = time.Now().Format("2006-01-02 15:04:05")
			return
		}
	}
}
