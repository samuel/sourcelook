# Build the sample package.
{ pkgs ? import <nixpkgs> { } }:

pkgs.stdenv.mkDerivation rec {
  pname = "sample";
  version = "1.0.0";
  src = ./.;
  installPhase = ''
    mkdir -p $out/bin
    cp ${pname} $out/bin/
  '';
}
