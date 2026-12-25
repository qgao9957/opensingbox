package core

// 一个够用就好的 YAML 输出器：只支持本项目要写的结构（有序映射、数组、标量）。
// 不引第三方 YAML 库，保持"纯标准库"。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// omEntry 是映射里的一项；omap 保留写入顺序，生成的配置读起来像手写的。
type omEntry struct {
	K string
	V any
}

type omap []omEntry

func kv(k string, v any) omEntry { return omEntry{K: k, V: v} }

// encodeYAML 把 omap / map[string]any / []any / 标量渲染成 YAML 文本。
func encodeYAML(v any) []byte {
	var b bytes.Buffer
	switch t := v.(type) {
	case omap:
		writeMap(&b, t, "", "")
	case map[string]any:
		writeMap(&b, sortedMap(t), "", "")
	default:
		b.WriteString(scalar(v) + "\n")
	}
	return b.Bytes()
}

// sortedMap 把无序 map 转成按 key 排序的 omap（只在没有顺序信息时用）。
func sortedMap(m map[string]any) omap {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(omap, 0, len(keys))
	for _, k := range keys {
		out = append(out, kv(k, m[k]))
	}
	return out
}

// writeMap 写一个映射；firstPrefix 是第一行前缀（列表项是 "- "），contPad 是其余行前缀。
func writeMap(b *bytes.Buffer, m omap, firstPrefix, contPad string) {
	for i, e := range m {
		prefix := contPad
		if i == 0 {
			prefix = firstPrefix
		}
		writeEntry(b, prefix, contPad, e.K, e.V)
	}
}

func writeEntry(b *bytes.Buffer, prefix, contPad, key string, v any) {
	head := prefix + yamlKey(key)
	switch t := v.(type) {
	case omap:
		if len(t) == 0 {
			b.WriteString(head + ": {}\n")
			return
		}
		b.WriteString(head + ":\n")
		writeMap(b, t, pad(contPad)+"  ", pad(contPad)+"  ")
	case map[string]any:
		writeEntry(b, prefix, contPad, key, sortedMap(t))
	case []any:
		if len(t) == 0 {
			b.WriteString(head + ": []\n")
			return
		}
		if allScalar(t) {
			parts := make([]string, 0, len(t))
			for _, it := range t {
				parts = append(parts, scalar(it))
			}
			b.WriteString(head + ": [" + strings.Join(parts, ", ") + "]\n")
			return
		}
		b.WriteString(head + ":\n")
		for _, it := range t {
			writeItem(b, pad(contPad)+"  ", it)
		}
	case []string:
		list := make([]any, 0, len(t))
		for _, s := range t {
			list = append(list, s)
		}
		writeEntry(b, prefix, contPad, key, list)
	default:
		b.WriteString(head + ": " + scalar(v) + "\n")
	}
}

// writeItem 写一个列表项；映射项用 "- key: v" 起头，后续键对齐到 "- " 后面。
func writeItem(b *bytes.Buffer, at string, v any) {
	switch t := v.(type) {
	case omap:
		if len(t) == 0 {
			b.WriteString(at + "- {}\n")
			return
		}
		writeMap(b, t, at+"- ", at+"  ")
	case map[string]any:
		writeItem(b, at, sortedMap(t))
	case []any:
		if allScalar(t) {
			parts := make([]string, 0, len(t))
			for _, it := range t {
				parts = append(parts, scalar(it))
			}
			b.WriteString(at + "- [" + strings.Join(parts, ", ") + "]\n")
			return
		}
		// 极少用到：列表套列表时逐项缩进输出
		b.WriteString(at + "-\n")
		for _, it := range t {
			writeItem(b, at+"  ", it)
		}
	default:
		b.WriteString(at + "- " + scalar(v) + "\n")
	}
}

func pad(p string) string { return p }

func allScalar(list []any) bool {
	for _, it := range list {
		switch it.(type) {
		case omap, map[string]any, []any:
			return false
		}
	}
	return true
}

// yamlKey / scalar 一律用双引号，避免特殊字符把 YAML 写坏。
func yamlKey(k string) string {
	b, _ := json.Marshal(k)
	return string(b)
}

func scalar(v any) string {
	switch t := v.(type) {
	case nil:
		return "null"
	case string:
		b, _ := json.Marshal(t)
		return string(b)
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprintf("%d", t)
	case int64:
		return fmt.Sprintf("%d", t)
	case uint16:
		return fmt.Sprintf("%d", t)
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%.0f", t)
		}
		return strings.TrimRight(fmt.Sprintf("%.4f", t), "0")
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}
