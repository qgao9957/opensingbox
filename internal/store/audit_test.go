package store

import (
	"os"
	"testing"
)

func TestAuditAppendQuery(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	if err := ClearAudit(); err != nil {
		t.Fatal(err)
	}

	AppendAudit(AuditEntry{Actor: "key:HA", Group: "ops", Type: AuditControl, Action: "POST /api/core/restart", IP: "192.168.1.9"}, true)
	AppendAudit(AuditEntry{Actor: "key:监控", Group: "read", Type: AuditRead, Action: "GET /api/status", IP: "192.168.1.10"}, true)
	AppendAudit(AuditEntry{Actor: "面板密码", Group: "admin", Type: AuditConfig, Action: "修改设置", Target: "radius,theme", IP: "192.168.1.2"}, true)

	all := QueryAudit("", "", "")
	if len(all) != 3 {
		t.Fatalf("应该有 3 条，实际 %d", len(all))
	}
	// 新的在前
	if all[0].Action != "修改设置" {
		t.Fatalf("排序不对，最新一条是 %q", all[0].Action)
	}

	if got := QueryAudit("", AuditRead, ""); len(got) != 1 || got[0].Actor != "key:监控" {
		t.Fatalf("按类型过滤不对：%+v", got)
	}
	if got := QueryAudit("", "", "ops"); len(got) != 1 || got[0].Group != "ops" {
		t.Fatalf("按权限组过滤不对：%+v", got)
	}
	if got := QueryAudit("192.168.1.10", "", ""); len(got) != 1 {
		t.Fatalf("按 IP 搜索不对：%+v", got)
	}
	if got := QueryAudit("radius", "", ""); len(got) != 1 {
		t.Fatalf("按对象搜索不对：%+v", got)
	}

	// 持久化：文件里应该有 3 行，重启（清内存）后还能读回来
	if _, err := os.Stat(AuditPath()); err != nil {
		t.Fatalf("审计文件没写：%v", err)
	}
	auditMu.Lock()
	auditMem = nil
	auditMu.Unlock()
	if got := RecentAudit(); len(got) != 3 {
		t.Fatalf("从文件回读应该有 3 条，实际 %d", len(got))
	}

	// 关掉持久化：只进内存，不写文件
	AppendAudit(AuditEntry{Actor: "key:HA", Type: AuditRead, Action: "GET /api/nodes"}, false)
	if got := RecentAudit(); len(got) != 4 {
		t.Fatalf("内存里应该有 4 条，实际 %d", len(got))
	}
	auditMu.Lock()
	auditMem = nil
	auditMu.Unlock()
	if got := LoadAudit(); len(got) != 3 {
		t.Fatalf("不持久化的那条不该落盘，实际 %d 条", len(got))
	}
}

func TestAuditKeep(t *testing.T) {
	t.Setenv("OPENSINGBOX_ROOT", t.TempDir())
	_ = ClearAudit()
	for i := 0; i < AuditKeep+20; i++ {
		AppendAudit(AuditEntry{Actor: "循环", Type: AuditRead, Action: "GET /x"}, false)
	}
	if got := RecentAudit(); len(got) != AuditKeep {
		t.Fatalf("内存里应该只留 %d 条，实际 %d", AuditKeep, len(got))
	}
}
