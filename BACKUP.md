# Backup notes (EmberSky99)

Independent backup of https://github.com/byJoey/dun. LICENSE (MITNC-1.0) is kept unchanged as it requires.

- install.sh, README and the built-in self-update (`repo` in state.go) point to EmberSky99/dun.
- Releases: `v1.1.7` and later are built here by `.github/workflows/release.yml` (push a `v*` tag).
  `v1.x.x-upstream` releases are byte-identical copies of upstream binaries.

```bash
bash <(curl -fsSL https://github.com/EmberSky99/dun/releases/latest/download/install.sh)
```

## 定制 sing-box（内网免认证）
- `repo` / sing-box 下载源已改为 https://github.com/EmberSky99/sing-box-dun
- 该定制版让 VLESS/AnyTLS/Hysteria2 节点接受任意 UUID/密码（仅限内网自用）。
- 菜单「更新 sing-box」会拉定制版，不会再回退到官方 sing-box。

## 内网直连模式（v1.2.0 起）
- 不再需要域名和 Cloudflare：VLESS / AnyTLS / Hysteria2 都用自签证书（有效期 10 年）。
- 首次装协议时可输入自签 SNI，直接回车用默认 `updates.cdn-apple.com`；之后可在菜单 17 更换（会重签证书）。
- VLESS 改成 VLESS + Vision + 自签 TLS，不再「偷自己」（Reality）。
- 配合 sing-box-dun 定制内核：任意 UUID / 任意密码都能连。
- 客户端：链接里已带 `insecure=1` / `allowInsecure=1`，Clash 配置带 `skip-cert-verify: true`。
- 订阅：`https://<服务器IP>:<订阅端口>/<token>/sub`（自签 HTTPS，订阅端口在装 VLESS 时随机分配并放行）。
- Hysteria2 的 gecko 混淆密码仍需和服务端一致（它是传输层混淆，不是认证），用 dun 给的链接/订阅即可。
- CF WS 仍需 Cloudflare（它本来就是走 CF CDN）。
