# lunar-adblock

Windows wrapper that launches Lunar Client without launcher ads (CDP inject; no install files modified).

## Usage

```bat
go build -ldflags="-s -w" -o bin\lunar-adblock.exe .\cmd\lunar-adblock
bin\lunar-adblock.exe
```

Requires: Windows, Go 1.22+, Lunar Client installed.

Optional: `set LUNAR_EXE=C:\path\to\Lunar Client.exe` if auto-detect fails.
