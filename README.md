# Bytefetch

A CLI that calculates the language distribution percentages of your project and measures the file size.

Works on Linux, macOS, Windows and Android (Termux).

## New version install

Version 2 is rewritten in Go, so it is faster and works as a single binary.

If you are using an old version of bytefetch (1.2.2), its update command (`bytefetch -u`) will not install the new version. Update it manually:

```bash
npm install -g bytefetch@latest
bytefetch -v
```

If `bytefetch -v` still shows the old version, reinstall it:

```bash
npm uninstall -g bytefetch
npm install -g bytefetch@latest
hash -r
```

From version 2 onward, `bytefetch -u` works normally.

## Usage

```bash
bytefetch -r <unit>
```

Examples:

```bash
bytefetch -r        # sizes in bytes
bytefetch -r -kb    # sizes in kilobytes
bytefetch -r -mb    # sizes in megabytes
```

## Flags

| Flag | Description |
|---|---|
| `-r`, `--run` | run the tool |
| `-v`, `--version` | show the current version |
| `-u`, `--update` | update the package |
| `-h`, `--help` | show the help |

## Units

| Unit | Description |
|---|---|
| `-kb` | show sizes in kilobytes |
| `-mb` | show sizes in megabytes |
