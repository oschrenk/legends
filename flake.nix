{
  description = "Legends - scrape product listings from the Legends Game Store";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  # Offer prebuilt binaries from the Cachix cache so `nix profile install`
  # downloads instead of compiling. Consumers are prompted to trust these.
  nixConfig = {
    extra-substituters = [ "https://oschrenk.cachix.org" ];
    extra-trusted-public-keys = [
      "oschrenk.cachix.org-1:3JOMfkq2vFiLw4UsCVwzu8kWFBkuS/3DD5AojcO9pks="
    ];
  };

  outputs =
    { self, nixpkgs }:
    let
      # Single source of truth for the version: ./VERSION holds a bare semver
      # (e.g. 0.1.0); the "v" prefix is added by the taskfile release flow.
      version = nixpkgs.lib.fileContents ./VERSION;

      # Commit and build date come from the flake's own metadata, not from git
      # or the clock: both are fixed by the evaluated source, so the build
      # stays pure. `shortRev` is absent on a dirty tree, hence the fallbacks.
      commit = self.shortRev or self.dirtyShortRev or "unknown";

      # `lastModifiedDate` is UTC and unpunctuated (20260905172328); reshape it
      # into the same ISO-8601 the taskfile stamps for local builds.
      buildDate =
        let
          inherit (nixpkgs.lib) substring;
          d = self.lastModifiedDate;
        in
        "${substring 0 4 d}-${substring 4 2 d}-${substring 6 2 d}T${substring 8 2 d}:${substring 10 2 d}:${substring 12 2 d}Z";

      # aarch64-darwin only: it is what CI builds, so it is the only system the
      # binary cache is ever populated for. The code itself is pure Go and has
      # no platform constraint, so adding systems here needs no source change.
      systems = [
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs: rec {
        legends = pkgs.buildGoModule {
          pname = "legends";
          inherit version;
          src = self;

          # Regenerate after changing go.mod/go.sum: set to lib.fakeHash,
          # run `nix build`, then paste the expected hash from the error.
          vendorHash = "sha256-CGcCYQgU5HxH7lmsVYupmFeh+fdfJMOEUaKxPpnZbLw=";

          subPackages = [ "cmd/legends" ];

          ldflags = [
            "-s"
            "-w"
            "-X github.com/oschrenk/legends/internal/cli.Version=${version}"
            "-X github.com/oschrenk/legends/internal/cli.Commit=${commit}"
            "-X github.com/oschrenk/legends/internal/cli.BuildDate=${buildDate}"
          ];

          # `completion` is hidden (internal/cli/root.go) but not disabled, and
          # it reaches no network or config, so it is safe to run in the sandbox.
          nativeBuildInputs = [ pkgs.installShellFiles ];
          postInstall = ''
            installShellCompletion --cmd legends \
              --bash <($out/bin/legends completion bash) \
              --zsh <($out/bin/legends completion zsh) \
              --fish <($out/bin/legends completion fish)
          '';

          meta = {
            description = "Scrape product listings from the Legends Game Store";
            homepage = "https://github.com/oschrenk/legends";
            mainProgram = "legends";
          };
        };
        default = legends;
      });

      apps = forAllSystems (pkgs: rec {
        legends = {
          type = "app";
          program = "${self.packages.${pkgs.stdenv.hostPlatform.system}.legends}/bin/legends";
        };
        default = legends;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          packages = with pkgs; [
            go # go, language
            golangci-lint # go, linter runner
            gopls # go, lsp
            (runCommand "bsd-sed" { } "mkdir -p $out/bin; ln -s /usr/bin/sed $out/bin/sed") # sed, BSD before stdenv gnused
          ];
        };
      });
    };
}
