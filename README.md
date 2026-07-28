# lunar-adblock

Removes ads from Lunar Client by injecting a small DOM cleanup script via
Chromium DevTools. No Lunar files are modified.

 

## Use

```powershell
.\lunar-adblock.exe
```

Lunar launches automatically with ads stripped. Close Lunar when done.

**Custom install path:**

```powershell
$env:LUNAR_EXE = 'C:\Games\Lunar Client\Lunar Client.exe'
.\lunar-adblock.exe
```

**Auto-click "LAUNCH GAME"** (hands-free start):

```powershell
.\lunar-adblock.exe --auto-launch
```

## Build From Source

Requires Go 1.22+.

```powershell
.\scripts\build.ps1
```

## Limitations

Lunar Client updates can change ad components. Open an issue with your Lunar
version if ads return.

## License

MIT
