{
  description = "gh-dash - A development environment with Go tooling";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go toolchain
            go
            
            # Go development tools
            gotools        # contains goimports, godoc, etc.
            gopls          # Go language server
            go-tools       # staticcheck and other tools
            delve          # debugger
            
            # Build tools
            gnumake
            
            # Additional utilities
            git
          ];

          shellHook = ''
            echo "Go development environment loaded"
            echo "Go version: $(go version)"
          '';
        };
      }
    );
}
