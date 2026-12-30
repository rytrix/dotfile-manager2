# dotfile-manager2

A small command-line tool that symlinks your dotfiles into place. You list the
links in one config file, grouped into profiles (for example, one per machine),
and profiles can inherit from each other. It uses only the Go standard library.

## Build

Requires Go 1.27.5 or newer.

```sh
git clone https://github.com/rytrix/dotfile-manager2
cd dotfile-manager2
go build
```

This produces a `dotfile-manager2` binary in the current directory.

## Quick start

Create a file named `config` in your dotfiles repo:

```
# Shared by every machine
[base]
nvim -> ~/.config/nvim
bash/bashrc -> ~/.bashrc

[desktop inherits base]
quickshell -> ~/.config/quickshell
```

Then, from that directory:

```sh
# Preview: prints the links without creating them
dotfile-manager2 -deploy desktop -dryrun

# Create the links
dotfile-manager2 -deploy desktop

# Remove them again
dotfile-manager2 -clean desktop
```

**Changes are made immediately** unless you pass `-dryrun`, so preview first if
you're unsure what a profile will touch.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `-config <file>` | `config` | Config file to load |
| `-deploy <profile>` | | Create the profile's symlinks |
| `-clean <profile>` | | Remove the profile's symlinks and those from the last deploy |
| `-profiles` | `false` | List the available profiles and exit |
| `-dryrun` | `false` | Print actions without doing them |
| `-help` | `false` | Print usage |

## Config format

```
[profile]
source -> destination

[other-profile inherits profile]
source -> destination   # comment
```

- **Paths** can be absolute, start with `~/`, or be relative. Relative paths are
  resolved from the config file's directory, not your working directory.
- **Inheritance** is single-parent, but chains can be any length. If a
  child and its parent use the same destination, the child's source wins. Write
  the destination the same way in both: `~/.bashrc` and `/home/me/.bashrc` are
  treated as different entries, and either one may win.
- **Comments** start with `#` anywhere on a line, so paths can't contain `#`.
- **Invalid entries**, such as lines without `->`, are skipped without a warning.
- **`old`** is a reserved profile name.

## Behavior

**Deploying** first removes the links from the previous deploy, then creates the
new ones, so you can switch profiles without cleaning up by hand. The links that
were created are recorded in `<config>.old`, next to the config file. Keep that
file, but don't commit it, since it describes one machine's state.

**Cleaning** removes the given profile's links as well as everything recorded in
`<config>.old`, even if the last deploy was a different profile. It then deletes
`<config>.old`.

**Missing parent directories** of a destination are created on deploy, with mode
`0700`. Cleaning doesn't remove them.

**Existing files:**

- Real files and directories are never overwritten or removed. If one is in the
  way, that link fails with a message and the rest still go ahead.
- Existing symlinks at a destination are replaced on deploy and removed on
  clean, **wherever they point**, even if this tool didn't create them.

**Limitations:**

- Sources aren't checked, so a typo creates a dangling link.
- A failed individual link doesn't change the exit code. Status 1 means a larger
  error, such as an unreadable config, unknown profile or inheritance loop.

## Tests

```sh
go test ./...
```

The tests use temporary directories and don't touch your real home directory.

## License

[GNU General Public License v2](LICENSE)
