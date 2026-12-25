# 第三方组件与来源

opensingbox 不自带内核、不自带前端，安装时从各组件的**官方发行版**下载，
升级时重新取官方最新版。本仓库只发行自己写的面板与脚本。

| 组件 | 用途 | 来源 | 许可证 |
| --- | --- | --- | --- |
| sing-box | 代理内核，负责 TUN、DNS、路由、Clash API | https://github.com/SagerNet/sing-box/releases | GPL-3.0（本仓库不分发其二进制、不修改其源码） |
| zashboard | Web 仪表盘前端静态文件 | https://github.com/Zephyruso/zashboard/releases | MIT |
| sing-geosite / sing-geoip 规则集 | 分流规则（`geosite-cn.srs` / `geoip-cn.srs`） | https://github.com/SagerNet/sing-geosite、https://github.com/SagerNet/sing-geoip | GPL-3.0（规则数据由内核在运行时下载） |

## 关于 GPL 组件

- 安装脚本通过 HTTPS 从 `github.com/SagerNet/sing-box/releases` 直接下载官方发行包，
  本仓库与发行版附件中**不包含** sing-box 的二进制。
- 不对 sing-box 做任何修改，也不分发修改版本；需要对应源码时按 GPL-3.0 从上游获取。
- 如果将来把内核打进自建镜像，会同时提供对应源码与构建脚本。

## 关于 zashboard

- 安装脚本下载官方 `dist.zip` 静态文件，面板按原样托管在 `/ui/`，不改动其代码。
- 其原始版权与许可随包保留在 `panel/web/` 内（上游随包 LICENSE / 声明文件）。
- 未经上游许可，不要把 zashboard 改名后当成自己的产品发布；本项目只是托管官方发行版。

## 与闭源项目的区别

本项目从零编写，不包含、不复制任何闭源项目（含 Open-Box 等）的代码、脚本或品牌资源，
也不从其 Releases 拉取任何二进制。功能取舍参考了社区常见做法，实现全部来自
sing-box 官方文档与 zashboard 公共接口。
