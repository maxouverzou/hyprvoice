{
  description = "Hyprvoice development environment and package";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
      pkgsFor = system: import nixpkgs { inherit system; };
      runtimeTools = pkgs: with pkgs; [
        pipewire
        wl-clipboard
        wtype
        ydotool
        libnotify
      ];
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          crispasr = pkgs.callPackage ./nix/crispasr.nix { };
          hyprvoice = pkgs.buildGoModule {
            pname = "hyprvoice";
            version = "unstable";
            src = nixpkgs.lib.cleanSource self;
            vendorHash = "sha256-b1IsFlhj+xTQT/4PzL97YjVjjS7TQtcIsbeK3dLOxR4=";

            subPackages = [ "cmd/hyprvoice" ];
            nativeBuildInputs = [ pkgs.makeWrapper ];
            # Desktop integration tests require a running Wayland/PipeWire session.
            env.CI = "true";
            checkPhase = ''
              runHook preCheck
              go test -short ./...
              runHook postCheck
            '';

            postInstall = ''
              wrapProgram $out/bin/hyprvoice \
                --suffix PATH : ${pkgs.lib.makeBinPath (runtimeTools pkgs ++ [ self.packages.${system}.crispasr ])}
            '';

            meta = {
              description = "Voice-powered typing for Wayland/Hyprland";
              homepage = "https://github.com/maxouverzou/hyprvoice";
              license = pkgs.lib.licenses.mit;
              mainProgram = "hyprvoice";
              platforms = systems;
            };
          };
          default = self.packages.${system}.hyprvoice;
        });

      devShells = forAllSystems (system:
        let
          pkgs = pkgsFor system;
        in
        {
          default = pkgs.mkShell {
            packages = [ pkgs.go pkgs.gopls pkgs.gotools self.packages.${system}.crispasr ] ++ runtimeTools pkgs;
          };
        });
    };
}
