package store

import "testing"

// TestHealthStat 校验可用率、延迟、抖动的算法。
func TestHealthStat(t *testing.T) {
	h := Health{Samples: []HealthSample{
		{At: "t1", Real: 100, OK: true},
		{At: "t2", Real: 120, OK: true},
		{At: "t3", OK: false},
	}}
	st := h.Stat()
	if st.Tries != 3 || st.OK != 2 {
		t.Fatalf("tries/ok = %d/%d, want 3/2", st.Tries, st.OK)
	}
	if got := int(st.Avail*100 + 0.5); got != 67 {
		t.Fatalf("avail = %d%%, want 67%%", got)
	}
	if st.Delay != 120 {
		t.Fatalf("delay = %d, want 120（最近一次成功）", st.Delay)
	}
	if st.Avg != 110 {
		t.Fatalf("avg = %d, want 110", st.Avg)
	}
	if st.Jitter != 20 {
		t.Fatalf("jitter = %d, want 20", st.Jitter)
	}
	if st.LastOK {
		t.Fatal("最近一次是失败，LastOK 应为 false")
	}
	if st.At != "t3" {
		t.Fatalf("at = %q, want t3", st.At)
	}
}

// TestHealthAddKeep 校验样本裁剪：只保留最近 keep 条。
func TestHealthAddKeep(t *testing.T) {
	h := Health{}
	for i := 0; i < 6; i++ {
		h.Add(HealthSample{Real: i + 1, OK: true}, 3)
	}
	if len(h.Samples) != 3 {
		t.Fatalf("samples = %d, want 3", len(h.Samples))
	}
	if h.Samples[2].Real != 6 || h.Samples[0].Real != 4 {
		t.Fatalf("裁剪后样本不对：%+v", h.Samples)
	}
}

// TestHealthStatEmpty 没有样本时可用率按 1（未知不惩罚），延迟 0。
func TestHealthStatEmpty(t *testing.T) {
	st := Health{}.Stat()
	if st.Tries != 0 || st.Avail != 1 || st.Delay != 0 {
		t.Fatalf("空历史统计不对：%+v", st)
	}
}
