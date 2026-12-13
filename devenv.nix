{ lib, pkgs, ... }:

{
  packages = [
    (pkgs.go-bin.fromGoMod ./go.mod)
    pkgs.golangci-lint
  ];

  env.GOTOOLCHAIN = "local";
  env.GOEXPERIMENT = "simd";

  enterTest = "go test -count=1 ./...";

  scripts.lint.exec = "golangci-lint run ./...";

  scripts.bench = {
    exec = ./scripts/bench.sh;
    packages = [
      pkgs.gitMinimal
      pkgs.jq
      pkgs.rust-bin.stable."1.100.0".minimal
    ] ++ lib.optional pkgs.stdenv.hostPlatform.isLinux pkgs.util-linux;
  };
}
