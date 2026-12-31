package store

import "strings"

// APIModule 是权限勾选表里的一行（模块）。
//
//	Read  为 false 的模块不能读
//	Write 为 false 的模块只有只读能力（比如日志）
type APIModule struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Desc  string `json:"desc"`
	Sec   string `json:"sec"`   // 分组：front 前台 / setting 设置
	Write bool   `json:"write"` // 是否支持写权限
}

// APIModules 返回全部可授权的模块，顺序与面板页签一致。
func APIModules() []APIModule {
	return []APIModule{
		{Key: "overview", Label: "概览", Desc: "系统资源、服务状态、流量统计与实时速率", Sec: "front", Write: true},
		{Key: "proxy", Label: "代理", Desc: "策略组与节点状态、解锁信息、单点测速与实时切换出口", Sec: "front", Write: true},
		{Key: "diag", Label: "路由与排错", Desc: "路由诊断、跨出口对比测速与终端链路测试", Sec: "front", Write: true},
		{Key: "conn", Label: "连接", Desc: "实时活跃连接查询、连接订阅与关闭陈旧连接", Sec: "front", Write: true},
		{Key: "logs", Label: "日志", Desc: "实时日志流与脱敏后的近期内核 / 面板日志查询（只读）", Sec: "front", Write: false},
		{Key: "settings", Label: "设置", Desc: "读取全部设置项", Sec: "front", Write: true},
		{Key: "subs", Label: "订阅管理", Desc: "订阅链接、节点拉取与多订阅合并", Sec: "setting", Write: true},
		{Key: "out", Label: "出站节点", Desc: "默认出口、出口组与节点排序", Sec: "setting", Write: true},
		{Key: "route", Label: "目标分流", Desc: "分流策略、13 类目标出口与规则集刷新", Sec: "setting", Write: true},
		{Key: "dev", Label: "终端分流", Desc: "按终端/网段指定出口、限速与终端名称", Sec: "setting", Write: true},
		{Key: "chain", Label: "链式代理", Desc: "多跳链路编排", Sec: "setting", Write: true},
		{Key: "share", Label: "共享网络", Desc: "局域网共享端口、账号密码与订阅分享", Sec: "setting", Write: true},
		{Key: "dns", Label: "DNS", Desc: "DNS 劫持、上游、指定域名、重写与过滤名单", Sec: "setting", Write: true},
		{Key: "apikey", Label: "API", Desc: "密钥与操作审计（管理接口默认拒绝 Key 访问）", Sec: "setting", Write: true},
		{Key: "panel", Label: "前端面板", Desc: "主题、布局、检测阈值与测试站点", Sec: "setting", Write: true},
		{Key: "core", Label: "后端设置", Desc: "内核切换与更新、TUN、测速评分、导入导出", Sec: "setting", Write: true},
	}
}

// ModuleByKey 按 key 找模块。
func ModuleByKey(k string) APIModule {
	for _, m := range APIModules() {
		if m.Key == k {
			return m
		}
	}
	return APIModule{}
}

// ModuleLabel 返回模块中文名，找不到就原样返回。
func ModuleLabel(k string) string {
	if m := ModuleByKey(k); m.Label != "" {
		return m.Label
	}
	return k
}

// CleanModules 去重、去空、丢掉不认识的模块。
func CleanModules(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" || seen[v] || ModuleByKey(v).Key == "" {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
