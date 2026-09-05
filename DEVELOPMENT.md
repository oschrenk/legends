# Development

## Requirements

- [Go](https://go.dev/) — `brew install go`
- [Task](https://taskfile.dev/) — `brew install go-task`
- [staticcheck](https://staticcheck.dev/) — `go install honnef.co/go/tools/cmd/staticcheck@latest`
- [gh](https://cli.github.com/) — `brew install gh` (for releases)
- [nix](https://nixos.org/) — optional, for `nix build` and the dev shell

## Commands

- `task artifacts` — Build release artifacts to `.release/`
- `task build` — Build binary
- `task clean` — Remove build artifacts
- `task install` — Install to `$GOPATH/bin/` and fish completion
- `task lint` — Lint (staticcheck, tidy, vet)
- `task release` — Create GitHub release with artifacts from `VERSION`
- `task run` — Run from source
- `task sha` — Generate SHA256 checksums
- `task tag` — Create and push git tag from `VERSION`
- `task test` — Run tests
- `task uninstall` — Remove from `$GOPATH/bin/` and fish completion
- `task updates` — Check for dependency updates
- `task version` — Show current version info

## Nix

The flake is the packaging path. `./VERSION` holds a bare semver and is the
single source of truth: `flake.nix` reads it, the taskfile adds the `v` prefix
for git tags. `Commit` and `BuildDate` are stamped from the flake's own
`self.shortRev` and `self.lastModifiedDate`, so a nix build needs no git.

- `nix build .#legends` — Build the package, output in `./result`
- `nix flake check` — Evaluate every flake output
- `nix run .#legends -- scrape` — Run without installing
- `nix develop` — Dev shell with go, golangci-lint and gopls
- `direnv allow` — Enter that shell automatically

`.envrc` is not tracked, because the global gitignore excludes it. Recreate
it with one line; `readlink` resolves the flake by its real path, so direnv
also works when the checkout is reached through a symlink.

```bash
use flake "$(dirname $(readlink -f ./flake.nix))"
```

After changing `go.mod` or `go.sum`, refresh `vendorHash` in `flake.nix`: set it
to `nixpkgs.lib.fakeHash`, run `nix build`, then paste the expected hash from
the error.

The `build` workflow builds `.#legends` on a macos runner and pushes the result
to the `oschrenk` Cachix cache, so `nix profile install` downloads instead of
compiling. It needs the `CACHIX_AUTH_TOKEN` repository secret.

## Release

1. Increase the version number in `VERSION`
2. Ensure all changes are committed and pushed
3. `task release` to build artifacts, tag and create the GitHub release
4. `task sha` to get hashes
5. Update [homebrew-made](https://github.com/oschrenk/homebrew-made) with new version and SHA
6. `brew update && brew upgrade legends`
