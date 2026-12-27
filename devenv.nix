{ pkgs, lib, ... }:

{
  languages.go.enable = true;

  packages = [
    pkgs.bun
    pkgs.gtk4
    pkgs.webkitgtk_6_0
  ];

  enterShell = ''
    export LD_LIBRARY_PATH="${lib.makeLibraryPath [ pkgs.glib pkgs.gtk4 pkgs.gdk-pixbuf pkgs.pango pkgs.cairo pkgs.webkitgtk_6_0 ]}''${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
    export XDG_DATA_DIRS="${pkgs.gtk4}/share/gsettings-schemas/${pkgs.gtk4.name}''${XDG_DATA_DIRS:+:$XDG_DATA_DIRS}"
    export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1
  '';

  scripts.run.exec = ''
    bun install && bun run build:web
    go run .
  '';

  scripts."run-gl".exec = ''
    export GSK_RENDERER=gl
    bun install && bun run build:web
    go run .
  '';
}
