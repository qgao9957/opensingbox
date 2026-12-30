package store

// 节点健康历史：面板每做一次测速 / 健康检测就给节点记一条样本，用来算
// 可用率、健康检测次数和抖动（延迟波动）；带宽测速结果也存这里。
// 只保留最近若干条（默认 40），所以文件不会随着时间无限长大。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// HealthSample 是一次健康检测的结果。
type HealthSample struct {
	At   string `json:"at"`
	TCP  int    `json:"tcp,omitempty"`
	Real int    `json:"real,omitempty"`
	OK   bool   `json:"ok"`
}

// Health 是一个节点的健康历史。Samples 按时间先后排，末尾是最新一条。
type Health struct {
	Samples []HealthSample `json:"samples,omitempty"`
	BW      float64        `json:"bw,omitempty"`    // 带宽估算（Mbps，最近一次）
	BWAt    string         `json:"bw_at,omitempty"` // 带宽测速时间
}

// HealthMap 是 tag → 健康历史。
type HealthMap map[string]Health

// HealthKeep 是每个节点默认保留的样本条数上限。
const HealthKeep = 40

// HealthPath 是健康历史的落盘位置。
func HealthPath() string { return filepath.Join(DataDir(), "health.json") }

// LoadHealth 读健康历史，文件不存在或坏了都返回空表。
func LoadHealth() HealthMap {
	out := HealthMap{}
	b, err := os.ReadFile(HealthPath())
	if err != nil {
		return out
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return HealthMap{}
	}
	if out == nil {
		out = HealthMap{}
	}
	return out
}

// SaveHealth 写健康历史（原子替换）。
func SaveHealth(m HealthMap) error {
	if m == nil {
		m = HealthMap{}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return err
	}
	tmp := HealthPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, HealthPath())
}

// Add 追加一条样本并裁掉最老的，keep<=0 时用默认值。
func (h *Health) Add(s HealthSample, keep int) {
	if keep <= 0 {
		keep = HealthKeep
	}
	h.Samples = append(h.Samples, s)
	if len(h.Samples) > keep {
		h.Samples = append([]HealthSample(nil), h.Samples[len(h.Samples)-keep:]...)
	}
}

// HealthStat 是从历史里算出来的汇总指标。
type HealthStat struct {
	Tries  int     // 健康检测次数
	OK     int     // 成功次数
	Avail  float64 // 可用率 0~1；没有样本时按 1 算（未知不惩罚）
	Delay  int     // 最近一次有效延迟（真连接优先，其次 TCP）
	Avg    int     // 成功样本的平均延迟
	Jitter int     // 抖动：相邻两次延迟差的平均绝对值（ms）
	At     string  // 最近一次检测时间
	BW     float64 // 带宽估算（Mbps）
	BWAt   string  // 带宽测速时间
	LastOK bool    // 最近一次检测是否成功
}

// Stat 从样本里算延迟、可用率与抖动。
func (h Health) Stat() HealthStat {
	st := HealthStat{Avail: 1, BW: h.BW, BWAt: h.BWAt, LastOK: true}
	delays := make([]int, 0, len(h.Samples))
	sum := 0
	for _, s := range h.Samples {
		st.Tries++
		st.At = s.At
		d := s.Real
		if d <= 0 {
			d = s.TCP
		}
		if s.OK && d > 0 {
			st.OK++
			delays = append(delays, d)
			sum += d
			st.Delay = d
			st.LastOK = true
		} else {
			st.LastOK = false
		}
	}
	if st.Tries > 0 {
		st.Avail = float64(st.OK) / float64(st.Tries)
	}
	if len(delays) > 0 {
		st.Avg = sum / len(delays)
	}
	if len(delays) > 1 {
		var diff int
		for i := 1; i < len(delays); i++ {
			d := delays[i] - delays[i-1]
			if d < 0 {
				d = -d
			}
			diff += d
		}
		st.Jitter = diff / (len(delays) - 1)
	}
	return st
}

// ResetHealth 清掉指定节点（tags 为空 = 全部）的健康历史，节点数据本身不动。
func ResetHealth(tags []string) (int, error) {
	hl := LoadHealth()
	if len(tags) == 0 {
		n := len(hl)
		if err := SaveHealth(HealthMap{}); err != nil {
			return 0, err
		}
		return n, nil
	}
	for _, t := range tags {
		delete(hl, t)
	}
	return len(tags), SaveHealth(hl)
}

// HealthNow 是写样本时统一用的时间格式（与 latency.json 保持一致）。
func HealthNow() string { return time.Now().Format("2006-01-02 15:04:05") }
