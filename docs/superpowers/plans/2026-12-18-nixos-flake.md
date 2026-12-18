# Standalone Nix Flake Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Do not delegate unless the user explicitly requests it.

**Goal:** Build and run ctrl3 on NixOS using a standalone flake while preserving its static binary and existing CLI.

**Architecture:** Add a flake that builds the existing dependency-free Go application with `buildGoModule` and exposes it as the default package and app on two Linux architectures. Document usage and verify an authenticated X11 session using Xvfb and simulated key events; fix existing authorization issues only if the tests expose them.

**Tech stack:** Nix flakes, nixpkgs, Go, Xvfb, xauth, XTEST.

**Spec:** `docs/superpowers/specs/2026-12-18-nixos-flake-design.md`

## Global constraints

- Support `x86_64-linux` and `aarch64-linux`; build with `CGO_ENABLED=0` and `vendorHash = null`.
- Preserve the existing CLI and default command; no package wrapper, NUR changes, system configuration, or Home Manager module.
- X11 with RECORD and valid authorization is required; global Wayland support is not included.
- Do not commit or push without user authorization.

## Review focus

- Locked-down X session: authenticate using a real xauth cookie rather than `-ac`.
- Incorrect or absent X credentials: connection must fail rather than report success.
- Commands with arguments: preserve individual arguments when triggered.
- Default action: document that `notify-send` must be available on PATH.
- Other target architecture: evaluate the output, and do not claim an aarch64 build passed without a suitable builder.

---

### Task 1: Package, document, and verify

**Files:**
- Create: `flake.nix`, `flake.lock`.
- Modify: `README.md`.
- Create if needed for repeatable integration verification: `tests/x11-integration.sh` and any focused Go test files.
- Modify `x11.go` only if a verified authorization failure requires a fix.

**Interfaces:**
- Consumes: `go.mod` and the existing `ctrl3` command-line interface.
- Produces: `packages.<system>.default` and `apps.<system>.default` for `x86_64-linux` and `aarch64-linux`; app program is the packaged `bin/ctrl3`.

- [ ] Before adding the flake, run `nix --extra-experimental-features 'nix-command flakes' flake show --no-write-lock-file` from the repository root and confirm it fails because `flake.nix` is absent.
- [ ] Add `flake.nix` using a pinned-by-lock nixpkgs input and `lib.genAttrs` for the two listed systems. Build with `pkgs.buildGoModule`, `pname = "ctrl3"`, a simple version, `src = self`, `vendorHash = null`, and `CGO_ENABLED = 0`. Expose the resulting package and an explicit default app. Generate `flake.lock` with `nix flake lock` using the required experimental features.
- [ ] Run `nix --extra-experimental-features 'nix-command flakes' flake show` and verify both systems expose the default package and app. With a native builder, run `nix --extra-experimental-features 'nix-command flakes' build .#` and `file result/bin/ctrl3`; verify the result is statically linked. Record any unavailable builders rather than claiming their builds passed.
- [ ] Run the packaged binary without `DISPLAY`; verify that it fails with the existing missing-display error. Check that running `nix run . --` resolves to the same executable behavior.
- [ ] In an isolated Xvfb session with access control enabled and a generated MIT-MAGIC-COOKIE-1 xauth file, start the packaged binary with a custom command that records two distinct arguments. Inject three Ctrl taps via XTEST (e.g. xdotool), and verify the command receives both exact arguments. Repeat with a wrong cookie and verify connection fails. Ensure the temporary X server and detector are cleaned up. Use a Nix shell for Xvfb, xauth, and xdotool if necessary; do not require them as ctrl3 runtime dependencies.
- [ ] If the authenticated session fails due to an existing ctrl3 authorization bug, first add a focused regression test demonstrating the failure, fix only the relevant X11 code, and repeat the Go and integration tests. If the failure is environmental, report the blocker instead of claiming compatibility.
- [ ] Update `README.md` with `nix run github:presto8/ctrl3 -- <command> [args...]`, local `nix build`, a flake-input package installation example, and XFCE autostart using a persistent installed executable. Explain that the default `notify-send` must be on PATH, that custom commands should use an accessible executable or absolute store path, and that X11/RECORD, `DISPLAY`, and X authorization are required. State that Wayland is unsupported.
- [ ] Run `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, and `nix --extra-experimental-features 'nix-command flakes' flake check`; verify outputs and report any unavailable network, builder, or graphical-session checks. Inspect `git diff` and `git status` without committing.
