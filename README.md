# lunar-adblock

Removes ads from Lunar Client. Does not touch Lunar's install files.

## Use

```powershell
.\lunar-adblock.exe
```

Lunar starts with ads blocked. Close Lunar when you are done.

If Lunar lives somewhere unusual, a file dialog asks for `Lunar Client.exe`.
The pick is remembered in a temp file and reused while that path stays valid.

Start the default Minecraft profile without clicking Launch:

```powershell
.\lunar-adblock.exe --auto-launch
```

That sends `lunarclient://launch` to the running launcher. Lunar drops early
URLs while its launch module is still loading, so this retries until the game
JVM is up. If the game crashes and the launcher stays open, it sends the URL
again.

The wrapper stops any running Lunar Client before starting a blocked one. On
machines with a broken IPv6 stack it also writes
`-Djava.net.preferIPv4Stack=true` into Lunar's global JVM arguments so the
game bootstrap stops crashing, a no-op where IPv6 works.

## How it works

Lunar is Electron (Chromium). The wrapper relaunches it with two kinds of
blocking.

**Network block.** Chromium `--host-rules` maps Overwolf and Google ad hosts
(`*.overwolf.com`, `*.googlesyndication.com`, `*.doubleclick.net`,
`*.googleadservices.com`) and Lunar's house-ad CDN
(`assets.lunarclientprod.com`, `launcherassets.lunarclientprod.com`) to
`0.0.0.0`. Each launch also appends domains from `blocklist.txt`, including
`*.` wildcards. This hits every window, even the launcher UI Lunar hides from
debugging. Ads already cached before the block existed get wiped once per
Lunar build.

**DOM injection.** Remote debugging stays on, and a cleanup script is
injected into every ad surface in case something slips the network block. The
wrapper re-injects on a 750 ms poll until Lunar closes.

Chromium 136+ ignores `--remote-debugging-port` unless `--user-data-dir` is
set. Lunar 3.7.x ships Chromium 142, so the wrapper passes Lunar's own profile
directory. Login and settings stay.

## Auto-update and blocklist

Release builds check GitHub Releases on launch and swap in a newer binary. A
`dev` build never does.

Add ad domains to `blocklist.txt` in this repo. Clients fetch it on the next
launch. No new release needed.

## Build from source

Go 1.22+.

```powershell
.\scripts\build.ps1
```

Release binaries get the git tag and self-update. Local builds are stamped
`dev`.

## Limitations

A Lunar update can change how ads arrive. The network list updates remotely.
DOM targets are heuristics. If ads come back, open an issue with your Lunar
version (file properties on `Lunar Client.exe`).

## License

MIT
