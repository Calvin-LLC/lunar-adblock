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

## How it works

Lunar is an Electron app (Chromium). The wrapper relaunches it with Chromium
remote debugging enabled and injects a DOM cleanup script into every ad
surface (the launcher windows and, on current Lunar, the Overwolf `adview`
webview where ads actually render).

Since Chromium 136, `--remote-debugging-port` is silently ignored unless an
explicit `--user-data-dir` is passed — Lunar 3.7.x ships Chromium 142, so
this wrapper automatically launches Lunar with its own detected profile
directory. No Lunar files are modified and your login/settings are preserved.

## Build From Source

Requires Go 1.22+.

```powershell
.\scripts\build.ps1
```

## Limitations

Lunar updates can change how ads are delivered. The injection targets are
heuristic, so a future Lunar may require a script update. If ads return, open
an issue with your Lunar version (shown in `Lunar Client.exe` file properties).

## License

MIT
