# Fastfile

Fastfile is a keyboard-driven terminal file browser for Linux. Browse directories side by side in Miller columns, preview files as you move, and collect items in a session buffer for later use. Inspect Git changes in a side panel, or press `Ctrl+Space` to return the selected path to your shell.

## Installation and usage

To download the latest release for Linux AMD64:

```sh
VERSION=$(curl -fsSL https://api.github.com/repos/obedecarvalho/fastfile/releases/latest | grep '"tag_name":' | cut -d '"' -f 4)
curl -fL -o fastfile "https://github.com/obedecarvalho/fastfile/releases/download/${VERSION}/fastfile-linux-${VERSION}-amd64"
```

For Linux ARM64, replace `amd64` with `arm64` in the download command.

```sh
chmod +x fastfile
./fastfile
```

To open another directory, run `./fastfile /home`. Use `./fastfile --help` to see the available options and `?` while browsing to see the shortcuts.

To run `fastfile` from any directory, install it in `$HOME/.local/bin`:

```sh
mkdir -p "$HOME/.local/bin"
mv fastfile "$HOME/.local/bin/fastfile"
```

If `$HOME/.local/bin` is not already in your `PATH`, add the following line to your shell configuration file (for example, `~/.bashrc` or `~/.zshrc`) and open a new terminal:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Then run `fastfile` or `fastfile /home`.

## Controls

| Key | Action |
| --- | --- |
| ↑/↓ or k/j | Move selection |
| →, l or Enter | Enter directory |
| ←, h or Backspace | Go to parent directory |
| g / G | First / last item |
| [ / ] | Shift columns manually |
| z | Zoom or restore the focused column |
| b / b0–b9 | Add the selected item to buffer 0 / the numbered buffer (also in Git view) |
| b / b0–b9 (buffer sidebar) | Remove the selected item / also add it to the numbered buffer |
| [ / ] (buffer sidebar) | Switch between nonempty buffers |
| Space b | Open, focus, or close the buffer |
| Space g | Open, focus, or close the Git status view |
| Space w | Open, focus, or close the worktrees view |
| Space f | Focus the files column |
| Page Up / Page Down | Navigate the side column by pages |
| . | Toggle hidden files |
| / | Filter names or side-column paths; Enter confirms and Esc clears |
| s | Change sort order between name, size and date |
| r | Refresh the listing and active Git statuses in the files or Git view |
| v | View a file with the configured pager (defaults to `$PAGER`) |
| e | Edit a file with the configured editor (defaults to `$EDITOR`) |
| d | Show Git differences for the selected item |
| y / yy | Copy the selected item's name / absolute path to the clipboard |
| Ctrl+g | Toggle Git indicators |
| ? | Open or close shortcuts; Esc also closes them |
| Ctrl+Space | Print the selection and exit (files column only) |
| q or Ctrl+C | Exit |

In the shortcuts list, use ↑/↓, k/j or Page Up/Page Down to scroll.

Copying requires `wl-copy`, `xclip`, `xsel`, or `pbcopy` to be available.

## Documentation

- [Usage and features](DOCS.md)
- [Configuration](DOCS.md#configuration)
- [Building and development](DEV.md)
- [Changelog](CHANGELOG.md)
