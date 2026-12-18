{
  description = "Run a command by tapping Ctrl three times on X11";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.11";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      packages = forAllSystems (system:
        let pkgs = nixpkgs.legacyPackages.${system};
        in {
          default = pkgs.buildGoModule {
            pname = "ctrl3";
            version = "0.1.0";
            src = self;
            vendorHash = null;
            env.CGO_ENABLED = 0;
            ldflags = [ "-s" "-w" ];
            meta = {
              description = "Run a command by tapping Ctrl three times on X11";
              mainProgram = "ctrl3";
              platforms = systems;
            };
          };
        });

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/ctrl3";
          meta.description = "Run a command by tapping Ctrl three times on X11";
        };
      });
    };
}
