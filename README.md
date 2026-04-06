# tav

`tav` is a small Tauri versioner written in Go.

It bumps a semantic version and syncs it into:

- `package.json`
- `Cargo.toml`
- `tauri.conf.json`

`package.json` and `Cargo.toml` are only updated when they already contain a `version` field. `tauri.conf.json` is always updated.

## Install

```bash
go install github.com/akarachen/tav@latest
```

## Usage

Run it from the root of a Tauri project:

```bash
tav patch
tav minor
tav major
tav alpha
tav beta
```

You can also point it at a specific project or config paths:

```bash
tav patch --dir /path/to/project
tav beta --package-json ./package.json --cargo-toml ./src-tauri/Cargo.toml --tauri-conf ./src-tauri/tauri.conf.json
```

## Version Rules

- `patch` increments `x.y.z` to `x.y.(z+1)`
- `minor` increments `x.y.z` to `x.(y+1).0`
- `major` increments `x.y.z` to `(x+1).0.0`
- `alpha` turns `1.2.3` into `1.2.4-alpha.1`, then increments `alpha.N`
- `beta` turns `1.2.3` into `1.2.4-beta.1`, then increments `beta.N`
- `patch` on a prerelease finalizes that same patch version, for example `1.2.4-beta.3` becomes `1.2.4`

## Notes

- `Cargo.toml` is parsed with a TOML library and its `version` field is updated as locally as possible instead of rewriting unrelated entries.
- If discovered version fields disagree across files, `tav` fails fast instead of guessing which one is source of truth.
