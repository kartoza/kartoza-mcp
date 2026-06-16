# SPDX-FileCopyrightText: 2026 Kartoza.com <info@kartoza.com>
# SPDX-License-Identifier: MIT
# Developed by Kartoza.com

{
  description = "Kartoza Spatial MCP — Go MCP server with DBSCAN clustering + brand-aligned mkdocs site.";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        # Python environment for the mkdocs site (Material + extensions).
        docsPython = pkgs.python3.withPackages (ps: with ps; [
          mkdocs
          mkdocs-material
          pymdown-extensions
        ]);
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go toolchain
            go
            geos
            pkg-config
            # Docs toolchain
            docsPython
            # Quality of life
            git
            gnumake
          ];

          shellHook = ''
            export CGO_ENABLED=1
            export CGO_LDFLAGS="-L${pkgs.geos}/lib -lgeos_c"
            export CGO_CFLAGS="-I${pkgs.geos}/include"

            echo "Kartoza Spatial MCP — dev shell ready."
            echo "  nix run .#build       Build static binary"
            echo "  nix run .#run         Run the MCP server on stdio"
            echo "  nix run .#test        Run the Go test suite"
            echo "  nix run .#format      gofmt all sources"
            echo "  nix run .#docs        Build the mkdocs site (strict)"
            echo "  nix run .#docs-serve  Serve the mkdocs site at :8000"
          '';
        };

        apps = let
          staticPkgs = pkgs.pkgsStatic;
          mkApp = name: script: {
            type = "app";
            program = "${pkgs.writeShellScriptBin name ''
              export CGO_ENABLED=1
              export CGO_LDFLAGS="-L${staticPkgs.geos}/lib -lgeos_c"
              export CGO_CFLAGS="-I${staticPkgs.geos}/include"
              export CC="${staticPkgs.stdenv.cc}/bin/${staticPkgs.stdenv.cc.targetPrefix}gcc"
              export PATH="${staticPkgs.go}/bin:${staticPkgs.pkg-config}/bin:${staticPkgs.stdenv.cc}/bin:$PATH"
              ${script}
            ''}/bin/${name}";
          };
          mkDocsApp = name: script: {
            type = "app";
            program = "${pkgs.writeShellScriptBin name ''
              export PATH="${docsPython}/bin:$PATH"
              ${script}
            ''}/bin/${name}";
          };
        in {
          build = mkApp "build" "go build -o spatial-cluster-static -ldflags '-extldflags \"-static\"' main.go";
          build-all = mkApp "build-all" ''
            echo "Building for x86_64-linux..."
            go build -o spatial-cluster-linux-amd64 -ldflags '-extldflags "-static"' main.go
            echo "Done."
          '';
          clean = mkApp "clean" "rm -f spatial-cluster spatial-cluster-static spatial-cluster-test spatial-cluster-linux-* && rm -rf site";
          test = mkApp "test" "go test -v ./...";
          format = mkApp "format" "go fmt ./...";
          run = mkApp "run" "go run -ldflags '-extldflags \"-static\"' main.go \"$@\"";
          docs = mkDocsApp "docs" "mkdocs build --strict";
          docs-serve = mkDocsApp "docs-serve" "mkdocs serve --dev-addr=0.0.0.0:8000";
          default = self.apps.${system}.run;
        };
      }
    );
}
