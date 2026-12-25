import io, sys, os

N = chr(10)
ROOT = sys.argv[1] if len(sys.argv) > 1 else '.'


def patch(path, pairs):
    full = os.path.join(ROOT, path)
    s = io.open(full, encoding='utf-8').read()
    for i, (old, new) in enumerate(pairs):
        c = s.count(old)
        if c != 1:
            print('!! %s #%d hit %d' % (path, i, c))
            sys.exit(1)
        s = s.replace(old, new)
    io.open(full, 'w', encoding='utf-8').write(s)
    print('patched', path)


patch('README.md', [
    ('- **支持 naive 协议**：订阅里的 `naive+https://` / `naive+quic://` 节点会被识别，这类节点只有 mihomo 内核能跑（sing-box 官方二进制缺 libcronet），面板会标出来。',
     '- **支持 naive 协议**：订阅里的 `naive+https://` / `naive+quic://` 节点会被识别。mihomo 是原生实现，直接能跑；sing-box 从 1.13.0 起也有 naive 出站（编译标签 `with_naive_outbound`），但它要调 Chromium 的 cronet 动态库，官方 Linux 包缺库、加载即 FATAL。所以面板会先用当前二进制试跑一次 naive 配置，探到能用才把这类节点写进 sing-box 配置，否则跳过并提示。'),
    ('| naive（`naive+https` / `naive+quic`） | ❌ 官方二进制缺 libcronet，节点会被跳过 | ✅ |',
     '| naive（`naive+https` / `naive+quic`） | ⚠️ 有 naive 出站（1.13.0+），但依赖 cronet 动态库；官方 Linux 包缺库，探测不通过时这些节点会被跳过 | ✅ 原生实现，不依赖 cronet |'),
    (N.join([
        'naive 只有 mihomo 内核支持（sing-box 官方二进制没带 libcronet，配置里写 naive 会直接起不来）。',
        '执行 `opensingbox core use mihomo`，或在面板里切到 mihomo，这些节点就会进策略组；',
        'sing-box 内核下它们会被自动跳过，其它协议不受影响。',
    ]),
     N.join([
        'naive 在 sing-box 侧是「有出站但要有 cronet 库」：1.13.0 起编进了 `with_naive_outbound`，',
        '可官方 Linux 发行包不带 libcronet，配置一加载就 `cronet: library not found` 然后 FATAL 退出。',
        '所以面板会先探测当前 `bin/sing-box`：探不过就在 sing-box 下跳过这些节点（其它协议不受影响），',
        '想立刻用就 `opensingbox core use mihomo`——mihomo 的 naive 是原生实现，直接能跑。',
        '如果你换上了带 cronet 的 sing-box（官方 Windows / Android 包，或自己带库编译的版本），',
        '探测会自动通过，naive 节点就会进 sing-box 的策略组。',
    ])),
])

patch('CHANGELOG.md', [
    (N.join([
        '- naive 只有 mihomo 内核能跑（sing-box 官方二进制缺 libcronet，`type: naive` 出站会 FATAL）；',
        '  sing-box 渲染时自动跳过这些节点并在导入/状态里提示，mihomo 渲染时保留并参与策略组。',
    ]),
     N.join([
        '- naive 在 mihomo 侧是原生实现，直接能跑；sing-box 从 1.13.0 起也有 naive 出站',
        '  （编译标签 `with_naive_outbound`），但运行时依赖 Chromium 的 cronet 动态库，',
        '  官方 Linux 发行包缺库，`sing-box check` 会 `cronet: library not found` 后 FATAL。',
        '- 新增 `internal/core/cronet.go`：用当前 `bin/sing-box` 试跑一份最小 naive 配置来判定能力，',
        '  结果按二进制大小 + 修改时间缓存。探测通过才把 naive 节点写进 sing-box 配置，否则跳过并提示；',
        '  mihomo 渲染始终保留。换成带 cronet 的 sing-box 后会自动生效，不用改代码。',
        '- `/api/status` 新增 `naive_singbox`（当前 sing-box 能否跑 naive），`/api/nodes` 的 `requires` 改为 `naive`，',
        '  面板文案由「只有 mihomo 能用」改成「mihomo 原生 / sing-box 需 cronet」。',
    ])),
])

patch('docs/api.md', [
    ('`nodes_mihomo`（只有 mihomo 能用的节点数）',
     '`nodes_mihomo`（naive 类节点数）、`naive_singbox`（当前 sing-box 能否跑 naive，即 cronet 是否可用）'),
    ('`requires`（例如 `"mihomo"`）', '`requires`（例如 `"naive"`）'),
    (N.join([
        'naive 节点（`naive` / `naive+https` / `naive+quic`）只能跑在 mihomo 上；选 sing-box 时它们会被跳过，',
        '`/api/nodes` 里 `usable=false`、`requires="mihomo"`。',
    ]),
     N.join([
        'naive 节点（`naive` / `naive+https` / `naive+quic`）：mihomo 原生支持；sing-box 虽然从 1.13.0 起有 naive 出站',
        '（`with_naive_outbound`），但运行时依赖 cronet 动态库，官方 Linux 包缺库会 FATAL。',
        '面板会拿当前 `bin/sing-box` 试跑一份最小 naive 配置来判定，`/api/status` 的 `naive_singbox` 就是这个结果：',
        '为 `false` 时 sing-box 渲染会跳过 naive 节点，`/api/nodes` 里它们 `usable=false`、`requires="naive"`；',
        '换成带 cronet 的 sing-box 后 `naive_singbox` 变 `true`，naive 就会进 sing-box 的策略组。',
    ])),
])

print('all ok')
