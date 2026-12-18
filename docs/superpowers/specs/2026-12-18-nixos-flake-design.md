# Standalone Nix flake design

## Intent

Make ctrl3 easy to run or install on NixOS and other Linux systems with Nix, without requiring the author's NUR. Keep the existing static binary and command-line interface.

## Scope and constraints

- Provide a standalone flake with a default package and app for `x86_64-linux` and `aarch64-linux`.
- Build from source using `buildGoModule`, `vendorHash = null` and `CGO_ENABLED=0`; retain a statically linked executable.
- Continue to require an X11 session with the RECORD extension and suitable X authorization. Wayland support is out of scope.
- Document running, installation, custom commands, and XFCE autostart. Do not configure a user's system or add a Home Manager module.
- The existing default action requires `notify-send` on the session's PATH; don't wrap or change the executable to provide it implicitly.

## Approaches

- **Standalone flake (selected):** package alongside the source, so `nix run` and flake-based installation work independently of NUR.
- **NUR package:** fits the author's existing NixOS configuration but requires another repository and does not provide the requested standalone experience.
- **Home Manager module:** could manage autostart declaratively, but adds session lifecycle and configuration scope that is not needed for this change.

## Verification

Check flake evaluation, native build, static linking, and execution with a custom command in an authenticated Xvfb session. Explicitly document any architecture or real-desktop checks that cannot be run. The implementer may add focused fixes if these checks reveal existing X11 authorization problems; such fixes must preserve the CLI and be covered by tests.
