{
  description = "RSS Flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-26.05";
    nixpkgs-unstable.url = "github:nixos/nixpkgs?ref=nixos-unstable";
  };

  outputs =
    { self, nixpkgs, nixpkgs-unstable }:
    let
      pkgs = import nixpkgs { system = "x86_64-linux"; };
      pkgs-unstable = import nixpkgs-unstable { system = "x86_64-linux"; };
    in
    {

      devShells.x86_64-linux.default = pkgs.mkShell {
        buildInputs = with pkgs; [
          go
          pkgs-unstable.bootdev-cli
          postgresql
        ];

        shellHook = ''
          exec zsh
        '';
      };
    };
}
