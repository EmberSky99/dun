# Backup notes (EmberSky99)

Independent backup of https://github.com/byJoey/dun. LICENSE (MITNC-1.0) is kept unchanged as it requires.

- install.sh, README and the built-in self-update (`repo` in state.go) point to EmberSky99/dun.
- Releases: `v1.1.7` and later are built here by `.github/workflows/release.yml` (push a `v*` tag).
  `v1.x.x-upstream` releases are byte-identical copies of upstream binaries.

```bash
bash <(curl -fsSL https://github.com/EmberSky99/dun/releases/latest/download/install.sh)
```
