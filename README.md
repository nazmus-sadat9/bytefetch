# Bytefetch

A CLI that calculates the language distribution percentages of your project and measures the file size.

Works on Linux, macOS, Windows and Android (Termux).

## Install

```bash
npm install -g bytefetch
```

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
