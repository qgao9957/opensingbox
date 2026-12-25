// Package store 负责 opensingbox 的目录布局与设置持久化。
package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DefaultRoot 是安装后的默认根目录，可用环境变量 OPENSINGBOX_ROOT 覆盖（便于测试与自定义部署）。
const DefaultRoot = "/opt/opensingbox"

// DefaultPanelPort 是新装时的默认面板端口。
const DefaultPanelPort = 3323

// Nodes 目录结构。
func Root() string {
	if v := os.Getenv("OPENSINGBOX_ROOT"); v != "" {
		return v
	}
	return DefaultRoot
}

func BinDir() string       { return filepath.Join(Root(), "bin") }
func DataDir() string      { return filepath.Join(Root(), "data") }
func LogDir() string       { return filepath.Join(Root(), "logs") }
func WebDir() string       { return filepath.Join(Root(), "panel", "web") }
func CorePath() string     { return filepath.Join(BinDir(), "sing-box") }
func ConfigPath() string   { return filepath.Join(DataDir(), "sing-box.json") }
func SettingsPath() string { return filepath.Join(DataDir(), "settings.json") }
func CoreLogPath() string  { return filepath.Join(LogDir(), "core.log") }
func PanelLogPath() string { return filepath.Join(LogDir(), "panel.log") }

// TUN 是 TUN 入站的参数。
type TUN struct {
	Address string `json:"address"`
	Stack   string `json:"stack"`
	MTU     int    `json:"mtu"`
}

// DNS 是内置 DNS 的上游。
type DNS struct {
	Direct string `json:"direct"`
	Proxy  string `json:"proxy"`
}

// Node 是一个出站节点，Outbound 为 sing-box 出站对象的原始 JSON。
type Node struct {
	Tag      string         `json:"tag"`
	Type     string         `json:"type"`
	Server   string         `json:"server"`
	Outbound map[string]any `json:"outbound"`
}

// Settings 是面板数据目录里的全部可管理状态。
type Settings struct {
	Version      int    `json:"version"`
	PanelPort    int    `json:"panel_port"`
	PasswordHash string `json:"password_hash"`
	PasswordSalt string `json:"password_salt"`
	Core         string `json:"core"`
	SubURL       string `json:"sub_url"`
	SubUpdated   string `json:"sub_updated"`
	Selected     string `json:"selected"`
	Nodes        []Node `json:"nodes"`
	DNS          DNS    `json:"dns"`
	TUN          TUN    `json:"tun"`
}

// Default 返回一份可以立即运行的默认设置。
func Default() *Settings {
	return &Settings{
		Version:   1,
		PanelPort: DefaultPanelPort,
		Core:      "sing-box",
		Nodes:     []Node{},
		DNS:       DNS{Direct: "223.5.5.5", Proxy: "https://1.1.1.1/dns-query"},
		TUN:       TUN{Address: "172.19.0.1/30", Stack: "gvisor", MTU: 9000},
	}
}

// Load 读取设置文件，不存在时返回默认设置。
func Load() (*Settings, error) {
	b, err := os.ReadFile(SettingsPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return nil, err
	}
	s := Default()
	if err := json.Unmarshal(b, s); err != nil {
		return nil, fmt.Errorf("设置文件损坏 %s: %w", SettingsPath(), err)
	}
	if s.PanelPort == 0 {
		s.PanelPort = DefaultPanelPort
	}
	return s, nil
}

// Save 原子写入设置文件（权限 0600，因为里面有密码散列）。
func (s *Settings) Save() error {
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := SettingsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, SettingsPath())
}

// HasPassword 判断面板是否已经设置过密码。
func (s *Settings) HasPassword() bool { return s.PasswordHash != "" && s.PasswordSalt != "" }

func pbkdf2Key(password, salt []byte, iter, keyLen int) []byte {
	h := sha256.New
	prf := hmac.New(h, password)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen
	var out []byte
	buf := make([]byte, 4)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf)
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

const hashIter = 120000

// SetPassword 用 PBKDF2-HMAC-SHA256 加盐保存密码。
func (s *Settings) SetPassword(password string) error {
	if len(password) < 6 {
		return errors.New("密码至少 6 位")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	key := pbkdf2Key([]byte(password), salt, hashIter, 32)
	s.PasswordSalt = hex.EncodeToString(salt)
	s.PasswordHash = hex.EncodeToString(key)
	return nil
}

// CheckPassword 以恒定时间比较密码。
func (s *Settings) CheckPassword(password string) bool {
	if !s.HasPassword() {
		return false
	}
	salt, err := hex.DecodeString(s.PasswordSalt)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(s.PasswordHash)
	if err != nil {
		return false
	}
	got := pbkdf2Key([]byte(password), salt, hashIter, len(want))
	return subtle.ConstantTimeCompare(want, got) == 1
}

func (s *Settings) sessionKey() []byte {
	sum := sha256.Sum256([]byte("opensingbox|" + s.PasswordSalt + "|" + s.PasswordHash))
	return sum[:]
}

// SessionToken 生成一个带过期时间的无状态会话令牌：<过期Unix>.<HMAC>。
func (s *Settings) SessionToken(ttl time.Duration) string {
	exp := strconv.FormatInt(time.Now().Add(ttl).Unix(), 10)
	mac := hmac.New(sha256.New, s.sessionKey())
	mac.Write([]byte(exp))
	return exp + "." + hex.EncodeToString(mac.Sum(nil))
}

// ValidSession 校验会话令牌。
func (s *Settings) ValidSession(token string) bool {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	mac := hmac.New(sha256.New, s.sessionKey())
	mac.Write([]byte(parts[0]))
	want := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(parts[1]))
}

// EnsureDirs 建立运行所需的目录。
func EnsureDirs() error {
	for _, d := range []string{BinDir(), DataDir(), LogDir(), WebDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
