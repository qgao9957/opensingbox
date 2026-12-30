package store

// 操作审计：把「谁、什么时候、用哪把钥匙、干了什么、成没成」记下来。
//
// 内存里始终留最近若干条（面板重启会丢）；开了「持久化」才会追加到
// data/audit.jsonl，重启后还能翻。文件只在读取时截取尾部，不做定期整理。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 审计事件类型。
const (
	AuditAuth    = "auth"    // 登录 / 鉴权
	AuditKey     = "key"     // 密钥管理
	AuditConfig  = "config"  // 改设置、订阅、导入
	AuditControl = "control" // 启停内核、切模式、测速、断连接
	AuditRead    = "read"    // 只读访问
)

// AuditEntry 是一条审计记录。
type AuditEntry struct {
	At     string `json:"at"`
	Actor  string `json:"actor"`            // 面板密码 / key:名称 / 匿名
	Group  string `json:"group,omitempty"`  // 来源权限组
	Type   string `json:"type"`             // auth / key / config / control / read
	Action string `json:"action"`           // 人话描述
	Target string `json:"target,omitempty"` // 操作对象
	Result string `json:"result"`           // ok / fail
	IP     string `json:"ip,omitempty"`
}

// AuditKeep 是保留条数上限（内存与回读都按这个截）。
const AuditKeep = 500

var (
	auditMu  sync.Mutex
	auditMem []AuditEntry
)

// AuditPath 是审计日志的落盘位置。
func AuditPath() string { return filepath.Join(DataDir(), "audit.jsonl") }

// AuditTypes 给前端下拉用。
func AuditTypes() []map[string]string {
	return []map[string]string{
		{"value": AuditAuth, "label": "登录与鉴权"},
		{"value": AuditKey, "label": "密钥管理"},
		{"value": AuditConfig, "label": "配置变更"},
		{"value": AuditControl, "label": "内核与连接"},
		{"value": AuditRead, "label": "只读访问"},
	}
}

// AppendAudit 记一条；persist=true 时同时追加到文件。
func AppendAudit(e AuditEntry, persist bool) {
	if e.At == "" {
		e.At = time.Now().Format("2006-01-02 15:04:05")
	}
	if e.Result == "" {
		e.Result = "ok"
	}
	auditMu.Lock()
	auditMem = append(auditMem, e)
	if len(auditMem) > AuditKeep {
		auditMem = append([]AuditEntry(nil), auditMem[len(auditMem)-AuditKeep:]...)
	}
	auditMu.Unlock()

	if !persist {
		return
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(AuditPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

// LoadAudit 从文件读审计记录（读尾部 AuditKeep 条，顺序保持写入顺序）。
func LoadAudit() []AuditEntry {
	b, err := os.ReadFile(AuditPath())
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > AuditKeep {
		lines = lines[len(lines)-AuditKeep:]
	}
	out := make([]AuditEntry, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		var e AuditEntry
		if json.Unmarshal([]byte(ln), &e) == nil {
			out = append(out, e)
		}
	}
	return out
}

// RecentAudit 返回内存里的记录；内存是空的（刚重启）就从文件读回来当底稿。
func RecentAudit() []AuditEntry {
	auditMu.Lock()
	defer auditMu.Unlock()
	if len(auditMem) == 0 {
		auditMem = LoadAudit()
	}
	return append([]AuditEntry(nil), auditMem...)
}

// QueryAudit 按关键词 / 类型 / 权限组过滤，返回时间倒序（新的在前）。
func QueryAudit(q, typ, group string) []AuditEntry {
	all := RecentAudit()
	q = strings.ToLower(strings.TrimSpace(q))
	out := make([]AuditEntry, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		e := all[i]
		if typ != "" && e.Type != typ {
			continue
		}
		if group != "" && e.Group != group {
			continue
		}
		if q != "" {
			hay := strings.ToLower(e.Actor + " " + e.Action + " " + e.Target + " " + e.IP + " " + e.Result)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, e)
	}
	return out
}

// ClearAudit 清空审计（内存 + 文件）。
func ClearAudit() error {
	auditMu.Lock()
	auditMem = nil
	auditMu.Unlock()
	if err := os.Remove(AuditPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
