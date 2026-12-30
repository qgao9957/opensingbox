package panel

import (
	"testing"

	"github.com/qgao9957/opensingbox/internal/store"
)

// TestScoreParts 校验三个维度的分段函数。
func TestScoreParts(t *testing.T) {
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"delay 50ms", delayScore(50), 100},
		{"delay 640ms", delayScore(640), 100 * 560.0 / 1120},
		{"delay 1500ms", delayScore(1500), 0},
		{"jitter 5ms", jitterScore(5), 100},
		{"jitter 105ms", jitterScore(105), 50},
		{"jitter 300ms", jitterScore(300), 0},
		{"bw 120Mbps", bwScore(120, [3]int{5, 20, 100}), 100},
		{"bw 20Mbps", bwScore(20, [3]int{5, 20, 100}), 70},
		{"bw 2.5Mbps", bwScore(2.5, [3]int{5, 20, 100}), 20},
	}
	for _, c := range cases {
		if diff := c.got - c.want; diff > 0.01 || diff < -0.01 {
			t.Errorf("%s = %.2f, want %.2f", c.name, c.got, c.want)
		}
	}
}

// TestGradeOf 校验阈值分档。
func TestGradeOf(t *testing.T) {
	th := [2]int{56, 70}
	for score, want := range map[int]string{85: "A", 70: "A", 69: "B", 56: "B", 55: "C", 0: "D"} {
		if got := gradeOf(score, th); got != want {
			t.Errorf("gradeOf(%d) = %s, want %s", score, got, want)
		}
	}
}

// TestNodeScore 校验加权与可用率折算。
func TestNodeScore(t *testing.T) {
	u := store.UIV2{WDelay: 40, WBW: 30, WJitter: 30}
	st := store.HealthStat{Tries: 4, OK: 4, Avail: 1, Delay: 100, Jitter: 0, BW: 50}
	score, grade := nodeScore(100, st, u)
	// 延迟 98.21×40 + 带宽 81.25×30 + 抖动 100×30 → 93.66
	if score < 92 || score > 96 {
		t.Fatalf("score = %d, want 92~96", score)
	}
	if grade != "A" {
		t.Fatalf("grade = %s, want A", grade)
	}
	// 可用率 1/4：分数被直接压到四分之一附近。
	st2 := store.HealthStat{Tries: 4, OK: 1, Avail: 0.25, Delay: 100, Jitter: 0, BW: 50}
	if s2, _ := nodeScore(100, st2, u); s2 > 30 {
		t.Fatalf("可用率 25%% 时 score = %d，应该被压到 30 以下", s2)
	}
	// 没测过带宽和抖动时，只按延迟分算（不因为缺数据被拖成 0）。
	st3 := store.HealthStat{Delay: 100}
	if s3, _ := nodeScore(100, st3, u); s3 < 95 || s3 > 100 {
		t.Fatalf("只有延迟时 score = %d，want 95~100", s3)
	}
	// 完全没数据 → 0 分 D。
	if s4, g4 := nodeScore(0, store.HealthStat{}, u); s4 != 0 || g4 != "D" {
		t.Fatalf("无数据时 score/grade = %d/%s, want 0/D", s4, g4)
	}
}

// TestBwProbe 校验带宽测速地址与体积。
func TestBwProbe(t *testing.T) {
	u := store.UIV2{BWSite: "cloudflare", BWMaxMB: 10}
	url, size := bwProbe(u)
	if size != 10<<20 {
		t.Fatalf("size = %d, want 10MB", size)
	}
	if url == "" {
		t.Fatal("url 为空")
	}
	u = store.UIV2{BWSite: "cachefly"}
	_, size = bwProbe(u)
	if size != 10<<20 {
		t.Fatalf("cachefly size = %d, want 10MB", size)
	}
	// 自带的特殊字符不应把 URL 拼坏（这里只检查前缀）
	u = store.UIV2{BWSite: "custom", BWCustom: "https://example.com/10mb.bin", BWMaxMB: 8}
	if url, size = bwProbe(u); url != "https://example.com/10mb.bin" || size != 8<<20 {
		t.Fatalf("custom probe = %s %d", url, size)
	}
}
