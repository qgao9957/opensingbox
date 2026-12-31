package store

// 面板 API Key：给脚本、外部工具（比如自建的监控、批量切换出口）用的访问凭证。
//
// 校验只依赖 token 的 sha256（Hash）；为了能在面板里「随时查看」，
// 另外用 data/apikey.key 里的随机密钥做 AES-GCM 加密存一份（Enc）。
// 密钥文件权限 0600，删掉它只会让已存密钥无法查看，不影响鉴权。

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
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
	// Modules 是自建权限组带的模块模板（read / write 两份模块 key 列表）。
	Modules map[string][]string `json:"modules,omitempty"`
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
// GroupBy 按 name 找权限组：先内置三档，再自建组，都没有就回落到只读。
func GroupBy(name string) APIGroup {
	name = strings.TrimSpace(name)
	for _, g := range APIGroups() {
		if g.Name == name {
			return g
		}
	}
	for _, g := range LoadAPIKeys().Groups {
		if g.Name == name {
			return g
		}
	}
	// 自定义：权限只看 Key 上勾的模块清单，组本身不带任何作用域
	if name == "custom" || name == "" {
		return APIGroup{Name: "custom", Label: "自定义", Desc: "按勾选的模块逐项授权"}
	}
	return APIGroups()[0]
}

func groupByBuiltin(name string) APIGroup {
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
	Enc      string `json:"enc,omitempty"` // AES-GCM 加密后的明文，供面板随时回显
	Prefix   string `json:"prefix"`
	Created  string `json:"created"`
	LastUsed string `json:"last_used,omitempty"`
	ExpireAt string `json:"expire_at,omitempty"`
	Uses     int    `json:"uses"`
	Enabled  bool   `json:"enabled"`
	// Read / Write 是模块级权限（勾选表）。为空表示按权限组的粗粒度作用域走，
	// 老版本建的 Key 因此不受影响。
	Read  []string `json:"read,omitempty"`
	Write []string `json:"write,omitempty"`
}

// CanRead 判断这把 Key 能不能读某个模块。
func (k APIKey) CanRead(mod string) bool {
	if mod == "" {
		return true
	}
	if len(k.Read) == 0 && len(k.Write) == 0 {
		return KeyCan(k.Group, ScopeRead)
	}
	if contains(k.Read, mod) {
		return true
	}
	// 勾了写权限自动带读权限，与面板上的说明一致
	return contains(k.Write, mod)
}

// CanWrite 判断这把 Key 能不能写某个模块。
func (k APIKey) CanWrite(mod string) bool {
	if mod == "" {
		return true
	}
	if len(k.Read) == 0 && len(k.Write) == 0 {
		return KeyCan(k.Group, ScopeConfig) || KeyCan(k.Group, ScopeControl)
	}
	return contains(k.Write, mod)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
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
//
// Groups 是用户在面板上自建的权限组（权限预设），存在于内置三档之外。
type APIKeyStore struct {
	Keys   []APIKey   `json:"keys"`
	Groups []APIGroup `json:"groups,omitempty"`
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
func NewAPIKey(name, group string, days int, read, write []string) (APIKeyStore, APIKey, string, error) {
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
	if len(read) > 0 || len(write) > 0 {
		k.Read = CleanModules(read)
		k.Write = CleanModules(write)
		// 写权限自动带读权限
		for _, m := range k.Write {
			if !contains(k.Read, m) {
				k.Read = append(k.Read, m)
			}
		}
	}
	if enc, err := SealToken(token); err == nil {
		k.Enc = enc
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

// HasID 报告这把 Key 是否存在。
func (ks APIKeyStore) HasID(id string) bool {
	for _, k := range ks.Keys {
		if k.ID == id {
			return true
		}
	}
	return false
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

// ---------- 明文回显：AES-GCM + 本地密钥文件 ----------

// apiKeyFile 返回存放加解密密钥的文件路径。
func apiKeySecretPath() string { return filepath.Join(DataDir(), "apikey.key") }

// apiKeySecret 读出（必要时生成）32 字节本地密钥。
func apiKeySecret() ([]byte, error) {
	path := apiKeySecretPath()
	if b, err := os.ReadFile(path); err == nil && len(b) == 32 {
		return b, nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, buf, 0o600); err != nil {
		return nil, err
	}
	return buf, nil
}

// SealToken 用本地密钥把明文 Key 加密成可存的字符串。
func SealToken(token string) (string, error) {
	key, err := apiKeySecret()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(token), nil)
	return base64.RawURLEncoding.EncodeToString(out), nil
}

// OpenToken 解开 SealToken 存下的密文。
func OpenToken(enc string) (string, error) {
	if strings.TrimSpace(enc) == "" {
		return "", errors.New("这把 Key 是旧版本建的，没存可回显的副本")
	}
	key, err := apiKeySecret()
	if err != nil {
		return "", err
	}
	raw, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return "", errors.New("密钥数据损坏")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("密钥数据损坏")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", errors.New("解不开：data/apikey.key 可能被换过，重新生成一把即可")
	}
	return string(plain), nil
}

// RevealKey 返回某把 Key 的明文（没有副本时返回错误）。
func (ks APIKeyStore) RevealKey(id string) (string, error) {
	for _, k := range ks.Keys {
		if k.ID == id {
			return OpenToken(k.Enc)
		}
	}
	return "", errors.New("找不到这把 Key")
}

// RegenKey 换一把新 token（旧 token 立刻失效），返回新明文。
func (ks *APIKeyStore) RegenKey(id string) (string, error) {
	token := "obx_" + randHex(16)
	for i := range ks.Keys {
		if ks.Keys[i].ID != id {
			continue
		}
		ks.Keys[i].Hash = HashToken(token)
		ks.Keys[i].Prefix = token[:12]
		ks.Keys[i].Enc, _ = SealToken(token)
		ks.Keys[i].Uses = 0
		return token, nil
	}
	return "", errors.New("找不到这把 Key")
}
