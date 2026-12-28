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
