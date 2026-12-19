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

Lunar is Electron (Chromium). On launch, the wrapper attaches once to Lunar's
main process with `--inspect-brk=127.0.0.1:<port>`, installs an in-app hook
before Lunar's `main.js` executes, resumes Lunar, strips `--inspect-brk` from
`process.execArgv` so child processes never inherit it, closes the inspector
socket, and exits (unless `--auto-launch` is enabled). No files on disk are
modified, no Chromium flags are passed, and no wrapper process stays running
while you play.

Inside Lunar's main process, the hook does two things:

**In-app request block.** Wraps `session.webRequest.onBeforeRequest` on the
default session and every session created later (preserving Lunar's own
listeners such as `login.live.com` and the auto-updater). Requests to Overwolf
and Google ad hosts (`*.overwolf.com`, `*.googlesyndication.com`,
`*.doubleclick.net`, `*.googleadservices.com`), Lunar's house-ad CDN
(`assets.lunarclientprod.com`, `launcherassets.lunarclientprod.com`), and any
domains fetched from `blocklist.txt` are canceled before leaving the app. Ads
already cached before the block existed get wiped once per Lunar build.

**Window injection.** Listens for `web-contents-created` and `dom-ready` on
every window, reload, and webview, inserting hiding CSS natively and running
the debounced cleanup script as a fallback. The script pauses while a window
is hidden.

## Auto-update and blocklist

Release builds check GitHub Releases on launch and swap in a newer binary. A
`dev` build never does.

Add ad domains to `blocklist.txt` in this repo. Clients fetch it on the next
launch. No new release needed.

## Build from source

Go 1.26+.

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
