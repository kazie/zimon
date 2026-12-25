# Kiwix's own static build of the kiwix-tools release zimon pins, the one the
# container image has: nixpkgs can be releases behind. The version and SHA-256
# come from internal/kiwix/pins.go, so `just pin-kiwix` upgrades this too.
# Linux only.
#
# TEMPORARY, while nixpkgs has no kiwix-tools 4 (3.8.2 on 2026-12-25). Once it
# has the pinned release, flake.nix warns: then delete this file and use
# pkgs.kiwix-tools there again.
{
  lib,
  stdenvNoCC,
  fetchurl,
}:
let
  pins = builtins.readFile ../internal/kiwix/pins.go;
  # The first group of the only line of pins.go that matches.
  find =
    regex:
    lib.head (lib.findFirst (m: m != null) null (map (builtins.match regex) (lib.splitString "\n" pins)));
  version = find ''const Version = "([^"]+)"'';
  platform = "linux/${stdenvNoCC.hostPlatform.go.GOARCH}";
  pin = key: find ''.*"${platform}": .*${key}: *"([^"]+)".*'';
in
stdenvNoCC.mkDerivation {
  pname = "kiwix-tools";
  inherit version;
  src = fetchurl {
    url = "https://download.kiwix.org/release/kiwix-tools/${pin "Archive"}";
    sha256 = pin "SHA256";
  };
  dontStrip = true;
  installPhase = ''
    install -Dm755 -t $out/bin kiwix-*
  '';
  meta = {
    description = "Command line Kiwix tools (Kiwix's static build)";
    homepage = "https://kiwix.org";
    license = lib.licenses.gpl3Plus;
    platforms = [
      "x86_64-linux"
      "aarch64-linux"
    ];
  };
}
