package core

// 对外订阅输出：把本机合并好的节点编成其它客户端能吃的格式。
// 目前两种：Clash/mihomo 的精简 YAML（只要 proxies + proxy-groups）、
// 以及通用 base64 分享链接列表（见 internal/sub 的 Export）。

import "github.com/qgao9957/opensingbox/internal/store"

// RenderClashProvider 生成给其它 Clash 客户端订阅的精简配置：
// 只有 proxies 和 proxy-groups，不带 tun / dns，可以直接当配置或 proxy-provider 用。
func RenderClashProvider(s *store.Settings) ([]byte, []string, error) {
	proxies, names, skipped := mihomoProxies(s)
	chainProxies, chainNames, chainSkipped := mihomoChains(s)
	proxies = append(proxies, chainProxies...)
	skipped = append(skipped, chainSkipped...)
	allNames := make([]string, 0, len(names)+len(chainNames))
	allNames = append(allNames, names...)
	allNames = append(allNames, chainNames...)
	root := omap{kv("proxies", proxies)}
	if len(allNames) > 0 {
		root = append(root, kv("proxy-groups", proxyGroups(allNames, s.Selected, balanceMembers(names, s), chainNames)))
	}
	return encodeYAML(root), skipped, nil
}
