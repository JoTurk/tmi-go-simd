{ pkgs, ... }:

{
  packages = [
    (pkgs.go-bin.fromGoMod ./go.mod)
    pkgs.golangci-lint
  ];

  env.GOTOOLCHAIN = "local";
  env.GOEXPERIMENT = "simd";

  enterTest = "go test -count=1 ./...";

  scripts.lint.exec = "golangci-lint run ./...";
}
