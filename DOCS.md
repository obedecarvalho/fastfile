# Fastfile documentation

## Usage and options

To open another directory, pass its path as an argument, for example `./fastfile /home`.

Use `./fastfile --help` to show the version and available options.

With no argument, Fastfile opens the current directory. Browsing does not change files or execute selected files; the `e` shortcut opens an editor that can change them.

By default, you cannot navigate above the starting directory. Use `./fastfile --allow-parent /home` to allow navigation to parent directories. This is a navigation restriction, not a security barrier against symbolic links.

Press `Ctrl+Space` to exit and write the absolute path of the focused item to standard output. If no item is selected, the current directory path is written instead. Exiting with `q` or `Ctrl+C` writes no path.

Press `y` to copy the selected item's name, or `yy` in quick succession to copy its absolute path, without exiting. This also works in the buffer and Git views. It requires `wl-copy`, `xclip`, `xsel`, or `pbcopy`.

Use `--reload` to automatically refresh the listing and, when enabled, Git statuses every 5 seconds, for example `./fastfile --reload /home`.

Git indicators are disabled by default. Use `--git` to enable them at startup or press `Ctrl+g` to toggle them while browsing.

See the [shortcuts in the README](README.md#controls).

Press `z` to expand the focused column across the screen. Navigation continues to work in this mode; press `z` again to restore the column layout.

External programs use the terminal and return to the interface when they finish. The `v` and `e` shortcuts use commands configured in `fastfile.conf` or, if absent, `$PAGER` and `$EDITOR`, respectively. If they are not set, a message is displayed. Viewing and editing require a regular file. The listing and any active Git indicators are refreshed on return.

The `d` shortcut works even without `--git` and uses `git difftool` to open staged changes (index against HEAD) followed by unstaged changes (files against the index), including for directories. By default, Git opens the tool for each changed file; directory-capable tools can instead compare each set of changes together using `git_diff_dir`. Untracked files are not compared. If there are no tracked changes, no comparison is opened. Outside a repository, a message is displayed. Comparing two arbitrary files is not available.

The metadata bar above the shortcuts shows the selected item's size, modification time and permissions. For files containing null bytes within the first 256 KiB, it also shows the detected content type when available. It follows the focused panel. Symbolic links are marked with `@` and directories with `/`.

Press `b` to add or remove the selected file, directory or symbolic link from the session buffer; buffered items are marked with `★`. The buffer is discarded on exit. Press `Space b` to open or close its column and `Space f` to return focus to files. Paths are listed in insertion order relative to the starting directory, but identified by absolute path without resolving symbolic links. With the buffer focused, use the usual movement keys, `g`/`G` or Page Up/Page Down, `/` to filter the displayed paths, `b` to remove an item, and `v`, `e` or `d` to act on it. Enter and Ctrl+Space do not navigate or select buffer items. Missing items remain in the buffer until removed.

Press `z` while the buffer is focused to zoom it; press `z` again to restore the layout. In manual buffer zoom, `Space f` and `Space b` do nothing. If the terminal is too narrow, the buffer opens in automatic zoom: `Space b` closes it, and `z` restores the layout once the terminal is wide enough.

Press `Space g` to open the Git status view in the same side column; `Space b` switches back to the buffer without losing its contents. The Git view follows the repository of the focused directory column and lists changed and untracked files (not ignored files), with paths relative to the repository root and status markers. It works independently of the `Ctrl+g` indicators. Filtering, navigation, focus and zoom work like the buffer; `v`, `e`, and `d` act on the selected file. Deleted files remain listed, and `d` can be used on them. The filter is cleared when changing repositories. The view updates when opened, on `r`, after external commands, and with `--reload`; it reports a clean repository, a directory outside a repository, and Git errors separately.

While the Git view is focused, the directory column supplying its repository is marked with `◇` and a cyan border. Press `b` on a Git item to add it to or remove it from the buffer; `★` marks buffered items.

In Git repositories, `[A]` indicates a newly staged file, `[S]` indicates other staged changes, `[M]` indicates unstaged changes and `[?]` indicates untracked files. Markers can be combined, such as `[AM]`; directories aggregate the statuses of items they contain. Colors also indicate status, but the focused item retains its selection highlight. Press `r` to refresh statuses. Outside a repository or without Git installed, browsing works without Git indicators. Deleted files do not appear in the listing, but their existing directories receive the corresponding indicator.

The `[I]` marker identifies files and directories ignored by Git, distinguishing them from new (`[?]`) and modified (`[M]`) files. Items inside an ignored directory also receive `[I]`; this status is not aggregated to ancestor directories.

### External program configuration

Create `$HOME/.config/fastfile.conf` to define the commands used by the `e`, `v` and `d` shortcuts:

If the starting directory contains `.fastfile.conf`, Fastfile uses that file instead of the global configuration for all settings. The files are not merged. The chosen file remains in use when navigating to other directories.

To use another configuration file instead, pass `--config /path/to/fastfile.conf` (or `--config=/path/to/fastfile.conf`). Relative paths are resolved from the starting working directory. An explicitly specified file must exist and be readable; errors are shown when invoking an external tool.

Print a sample containing all supported settings with `fastfile --example-config`. For example, to create an alternative configuration:

```sh
fastfile --example-config > my-fastfile.conf
fastfile --config my-fastfile.conf
```

The sample preserves the defaults: editor and pager use environment variables, the Git difftool is not configured, and directory comparison and compact directories are disabled. Uncomment and edit the settings as needed.

```ini
# Each command may include arguments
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

Empty lines and lines beginning with `#` are ignored. Editor and pager commands accept arguments, quotes and escapes, without shell expansion or execution. Empty or missing `editor` and `pager` settings fall back to `$EDITOR` and `$PAGER`; for `git_diff`, a message is displayed if it is not configured. The file is read again each time a shortcut is invoked.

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

Then run `./fastfile` in the same terminal.
