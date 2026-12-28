# 备份说明（EmberSky99）

https://github.com/byJoey/dun 的独立备份，上游若删库也不影响部署安装。LICENSE（MITNC-1.0）按其要求原样保留。

- install.sh、README 和内置自更新（state.go 的 `repo`）都指向 EmberSky99/dun。
- 发布：`v1.1.7` 起由 `.github/workflows/release.yml` 构建（推 `v*` tag）。`v1.x.x-upstream` 是上游二进制的原样副本。
- sing-box 内核来自 https://github.com/EmberSky99/sing-box-dun（跟随上游 sing-box 的定制构建），菜单「更新 sing-box」从这里拉取。

```bash
bash <(curl -fsSL https://github.com/EmberSky99/dun/releases/latest/download/install.sh)
```
