# Fastfile documentation

## Command-line options

Run `fastfile` to open the current directory, or `fastfile /home` to open another directory. If the binary is not on your `PATH`, use `./fastfile` from the directory containing it.

| Option | Effect |
| --- | --- |
| `--help` | Show the version and available options. |
| `--allow-parent` | Allow navigation above the starting directory. |
| `--reload[=seconds]` | Refresh the listing and active Git statuses periodically. Defaults to five seconds; use `--reload=10` or `--reload 10` to set a positive whole number of seconds. A numeric directory immediately after `--reload` is interpreted as the interval; use `./10` to specify that directory instead. |
| `--git` | Enable Git status indicators in the file listing at startup. |
| `--show-hide` | Show hidden files at startup; `.` still toggles their visibility. |
| `--config FILE` | Use the specified [configuration file](#configuration). |
| `--example-config` | Print a sample configuration and exit. |

## Navigation, preview and metadata

See the [shortcuts in the README](README.md#controls), or press `?` while browsing.

By default, you cannot navigate above the starting directory. Use `fastfile --allow-parent /home` to allow navigation to parent directories. This is a navigation restriction, not a security barrier against symbolic links. Browsing does not change files or execute selected files.

The rightmost preview column shows the contents of the highlighted directory or a text preview of the highlighted file when the layout has room. The text preview is read-only and may be truncated. Use `v` to open the file in an [external pager](#external-tools).

Press `z` to expand the focused files column across the screen. Navigation continues to work in this mode; press `z` again to restore the column layout.

The metadata bar above the shortcuts follows the focused panel and shows the selected item's size, modification time and permissions. When a file contains null bytes within the first 256 KiB, the bar also shows the detected content type if available. In the file listing, symbolic links are marked with `@` and directories with `/`.

## Selection and clipboard

With the files column focused, press `Ctrl+Space` to exit and write the absolute path of the selected item to standard output. If no item is selected, Fastfile writes the current directory path instead. This shortcut does not select an item or exit from the side column. Exiting with `q` or `Ctrl+C` writes no path.

Press `y` to copy the selected item's name, or `yy` in quick succession to copy its absolute path, without exiting. This also works in the buffer and Git views. It requires `wl-copy`, `xclip`, `xsel`, or `pbcopy`.

## Side column

### Buffer

Press `b` to add or remove the selected file, directory or symbolic link from the session buffer; buffered items are marked with `★`. The buffer is discarded on exit. Press `Space b` to open or close its column and `Space f` to return focus to files. Paths are listed in insertion order relative to the starting directory, but identified by absolute path without resolving symbolic links.

When a side view is open but files are focused, its shortcut (`Space b`, `Space g`, or `Space w`) focuses the side view instead of closing it. Press the same shortcut again while the side view is focused to close it. Another shortcut switches views and focuses the sidebar.

With the buffer focused, use the usual movement keys, `g`/`G` or Page Up/Page Down, `/` to filter the displayed paths, `b` to remove an item, and `v`, `e` or `d` to act on it. `Enter` does not navigate to a buffer item. Missing items remain in the buffer until removed.

### Git status view

Press `Space g` to open the Git status view in the same side column; `Space b` switches back to the buffer without losing its contents. The Git view follows the repository of the focused directory column and groups files into Staged and Unstaged sections, with paths relative to the repository root and status markers. Untracked files appear under Unstaged; ignored files are omitted. A file changed both in the index and working tree appears in both sections. It works independently of the `Ctrl+g` indicators. Filtering, navigation, focus and zoom work like the buffer; `v`, `e`, and `d` act on the selected file. Deleted files remain listed, and `d` can be used on them. The filter is cleared when changing repositories. The view updates when opened, on `r`, after external commands, and with `--reload`; it reports a clean repository, a directory outside a repository, and Git errors separately.

Select a section heading and press `Enter` to expand or collapse it. The sections can be controlled independently.

The sidebar header shows the repository directory name and current branch. For a detached HEAD it shows `detached` and the short commit hash. The header is truncated when the sidebar is too narrow.

While the Git view is focused, the directory column supplying its repository is marked with `◇` and a cyan border. Press `b` on a Git item to add it to or remove it from the buffer; `★` marks buffered items.

### Worktrees

Press `Space w` to list the worktrees of the focused directory's repository. The current worktree is marked with `*` and listed first; the others are sorted by path. Each line shows the path and branch, with `detached`, `locked`, `prunable`, and `unavailable` indicators where applicable. Use `/` to filter by path or branch, and press `Enter` to navigate the files panel to the selected worktree. An inaccessible worktree stays in the list and reports an error when selected.

The list refreshes when opened, on `r`, after external commands and with `--reload`. Outside a repository or on a Git error, the view displays a message. This view does not create or remove worktrees.

### Side-column zoom

Press `z` while the side column is focused to zoom it; press `z` again to restore the layout when the terminal is wide enough. In manual zoom, `Space f` and the shortcut for closing the current view do nothing, but you can switch to the other side view. If the terminal is too narrow, the side column opens in automatic zoom and can still be closed with the shortcut for the current view (`Space b` for Buffer, `Space g` for Git).

## Git indicators in the file listing

Git indicators are disabled by default. Use `--git` to enable them at startup or press `Ctrl+g` to toggle them while browsing.

In Git repositories, markers have two positions: the first describes the index (staged changes), and the second the working tree (unstaged changes). A dot means no change in that position. For example, `[.M]` is an unstaged modification, `[M.]` a staged modification, `[MM]` both, `[.D]` an unstaged deletion, `[D.]` a staged deletion, and `[A.]` a staged addition. `[??]` identifies untracked files. Other letters follow Git's porcelain status codes, including renames and conflicts. Directories aggregate their contents; `*` in either position means multiple different statuses occur in that position. Colors also indicate status, but the focused item retains its selection highlight. Press `r` to refresh statuses. Outside a repository or without Git installed, browsing works without Git indicators. Deleted files do not appear in the listing, but their existing directories receive the corresponding indicator.

The `[!!]` marker identifies files and directories ignored by Git, distinguishing them from untracked (`[??]`) and modified (`[.M]`) files. Items inside an ignored directory also receive `[!!]`; this status is not aggregated to ancestor directories.

## External tools

The `v` and `e` shortcuts open a regular file in the configured pager or editor. If no command is configured, they use `$PAGER` or `$EDITOR`, respectively. If neither source provides a command for the shortcut, Fastfile displays a message. External programs use the terminal, and Fastfile refreshes the listing and active Git statuses when they return.

The `d` shortcut works even without `--git` and uses `git difftool` to open staged changes (index against HEAD) followed by unstaged changes (files against the index), including for directories. By default, Git opens the tool for each changed file; directory-capable tools can instead compare each set of changes together using `git_diff_dir`. Untracked files are not compared. If there are no tracked changes, no comparison is opened. Outside a repository, a message is displayed. Comparing two arbitrary files is not available.

## Configuration

### Configuration file selection

Fastfile uses one configuration file, in this order:

1. The file specified with `--config FILE` or `--config=FILE`, if provided. A relative path is resolved from the directory where you ran the command. For example, `fastfile --config custom.conf /home` opens `/home` but looks for `custom.conf` in your shell's current directory.
2. `.fastfile.conf` in the directory Fastfile opens at startup, if present.
3. `$HOME/.config/fastfile.conf`, if present.

The files are not merged, and browsing to another directory does not switch the chosen file. If Fastfile cannot read or parse it at startup, the interface uses the default layout settings. If the problem persists when you invoke an external tool, Fastfile reports the error then. If the file can be read and parsed but contains an invalid `compact_directories` or `sidebar_width` value, startup fails.

### Settings and examples

Print a sample containing all supported settings with `fastfile --example-config`. For example, to create an alternative configuration:

```sh
fastfile --example-config > my-fastfile.conf
fastfile --config my-fastfile.conf
```

The generated sample preserves the defaults: editor and pager use environment variables, Git difftool is not configured, directory comparison and compact directories are disabled, and the side-column width is automatic. Here is an example with custom values:

```ini
# Editor and pager commands may include arguments
editor = vim
pager = bat --paging=always
git_diff = meld
# Enable only if the Git difftool supports comparing directories
git_diff_dir = true
# Group chains of directories with a single visible directory child
compact_directories = true
# Side column width: auto or a percentage of the terminal width
sidebar_width = 35%
```

Empty lines and lines beginning with `#` are ignored. Editor and pager commands accept arguments, quotes and escapes, without shell expansion or execution. Fastfile rereads the file when you invoke `v`, `e` or `d`; `compact_directories` and `sidebar_width` are applied at startup.

For `git_diff`, specify only the name of a tool recognized or configured by Git, such as `meld` or `vimdiff` (see `git difftool --tool-help`). For custom tools, configure `difftool.<name>.cmd` in Git. Editor and pager commands receive the file path after `--`.

Set `git_diff_dir = true` to use Git's `--dir-diff` when the selected item is a directory. The tool opens once for staged changes and once for unstaged changes when each exists, rather than once per file. This option defaults to `false` and does not affect comparisons of individual files.

Set `compact_directories = true` to show chains such as `src/main/app/` as a single item when each directory has exactly one visible child and that child is a directory. The initial directory's listing is never compacted; grouping applies below it. The selected path and navigation point to the last directory in the chain. Hidden entries count only when hidden files are shown. Symbolic links are not grouped. This option defaults to `false` and is read at startup.

Set `sidebar_width` to `auto` (the default) or a whole percentage from `1%` to `99%`. The percentage applies to the terminal width for both Buffer and Git views and is read at startup. Zoom still uses the full terminal width; available space may constrain the configured width.

### Environment variable examples

Configure a pager for the `v` shortcut, for example:

```sh
export PAGER='less'
```

Or, to use `bat`:

```sh
export PAGER='bat --paging=always'
```

Configure an editor for the `e` shortcut, for example:

```sh
export EDITOR='vim'
```

Then run `fastfile` in the same terminal.
