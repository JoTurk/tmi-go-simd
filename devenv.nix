{ pkgs, ... }:

{
  packages = [ (pkgs.go-bin.fromGoMod ./go.mod) ];

  env.GOTOOLCHAIN = "local";
  env.GOEXPERIMENT = "simd";

  enterTest = ''
    go test -count=1 simd simd/archsimd
  '';
}
