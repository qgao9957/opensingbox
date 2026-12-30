package store

// 节点测速结果：面板里点「测速」时写入，渲染配置（挑负载均衡成员）时会读它。

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Latency 是一个节点的测速结果。
type Latency struct {
	TCP  int    `json:"tcp"`  // TCP 握手毫秒（0 = 没测到/失败）
	Real int    `json:"real"` // 真连接延迟毫秒（经内核实际请求，0 = 没测到/失败）
	At   string `json:"at"`   // 测速时间
	Err  string `json:"err,omitempty"`
}

// Effective 取用来排序的延迟：真连接优先，其次 TCP；都没有就当作很慢。
func (l Latency) Effective() int {
	switch {
	case l.Real > 0:
		return l.Real
	case l.TCP > 0:
		return l.TCP
	default:
		return 1 << 20
	}
}

// LatencyPath 是测速结果的落盘位置。
func LatencyPath() string { return filepath.Join(DataDir(), "latency.json") }

// LoadLatency 读测速结果，文件不存在或坏了都返回空表。
func LoadLatency() map[string]Latency {
	out := map[string]Latency{}
	b, err := os.ReadFile(LatencyPath())
	if err != nil {
		return out
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return map[string]Latency{}
	}
	if out == nil {
		out = map[string]Latency{}
	}
	return out
}

// SaveLatency 写测速结果（原子替换，别让半截文件把面板读挂）。
func SaveLatency(m map[string]Latency) error {
	if m == nil {
		m = map[string]Latency{}
	}
	for k, v := range m {
		if v.At == "" {
			v.At = time.Now().Format("2006-01-02 15:04:05")
			m[k] = v
		}
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(DataDir(), 0o755); err != nil {
		return err
	}
	tmp := LatencyPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, LatencyPath())
}

// Fastest 按测速结果挑出最快的 n 个节点名；没测过的排在最后。
// 用于「负载均衡组只在这几个优选节点里轮询」。
func Fastest(tags []string, n int) []string {
	if n <= 0 || len(tags) == 0 {
		return nil
	}
	lat := LoadLatency()
	sorted := make([]string, len(tags))
	copy(sorted, tags)
	sort.SliceStable(sorted, func(i, j int) bool {
		return lat[sorted[i]].Effective() < lat[sorted[j]].Effective()
	})
	if n > len(sorted) {
		n = len(sorted)
	}
	return sorted[:n]
}
