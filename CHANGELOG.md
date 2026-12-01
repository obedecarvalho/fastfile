# Changelog

## [0.4.0] - 2026-12-01

### Added

- Ten session buffers, with shortcuts to add or copy items to a numbered buffer and switch between nonempty buffers.
- Worktrees sidebar (`Space w`) with filtering, status indicators and navigation to a selected worktree.
- `--show-hide` to show hidden files at startup.
- Repository and branch information in the Git sidebar, including the commit hash for a detached HEAD.

### Changed

- Grouped Git sidebar changes into independently collapsible Staged and Unstaged sections. Files with changes in both appear in both sections; untracked files appear under Unstaged.
- Side-view shortcuts now focus an open sidebar before closing it, and switch directly between views.
- Improved Git status indicators to distinguish index and working-tree changes, including ignored files and staged deletions.

### Fixed

- Preview behavior when navigating empty directories.
- Git status handling for deleted files and repository errors.

## [0.3.0] - 2026-11-29

### Added

- Column zoom and smart directory compaction.
- Session buffer for collecting files, directories and symbolic links.
- Git status sidebar, including buffer integration and configurable width.
- Support for Git difftool directory comparisons.
- Custom and local configuration file paths.
- Shortcuts for copying item names and paths.
- `--example-config` to print a sample configuration.

### Changed

- Reworked file previews and moved item metadata to a separate bar.
- Changed the selection-and-exit shortcut from `Space` to `Ctrl+Space`.
- Replaced the previous preview controls with column zoom and side-column navigation.

## [0.2.1] - 2026-11-27

### Fixed

- Preview handling for text that is not valid UTF-8.

## [0.2] - 2026-11-27

### Added

- Controls to show, hide, expand and restore the preview.

### Changed

- Changed the interface language to English.

### Fixed

- Git diff view.

## [0.1] - 2026-11-27

### Added

- Linux file browser with keyboard navigation and focus mode.
- Git support and optional Git indicators.
- Automatic directory reload.
- Restricted navigation to the initial directory by default, with an option to allow parent directories.
- Shortcut to return the focused item's absolute path.
- Commands to view and edit files and show Git differences.
- Version display.

### Changed

- Renamed the project to Fastfile.
- Updated keyboard shortcuts and improved scrolling.
