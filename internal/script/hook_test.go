package script

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Calvin-LLC/lunar-adblock/internal/cdp"
	"github.com/Calvin-LLC/lunar-adblock/internal/config"
)

const hookProbeRunnerJS = `
setTimeout(() => {
  let userCalled = 0;
  const ses = globalThis.__ses;
  const wc = globalThis.__wc;
  ses.webRequest.onBeforeRequest({ urls: ["https://login.live.com/GetCredentialType.srf?*"] }, (d, cb) => {
    userCalled++;
    cb({ cancel: false });
  });
  if (wc._domReady) wc._domReady();
  const h = globalThis.__getActiveHandler();
  const check = (url) => {
    let out = null;
    h({ url }, (r) => { out = r; });
    return out && out.cancel === true;
  };
  const result = {
    execArgv: process.execArgv,
    blockedOverwolf: check("https://cdn.overwolf.com/ad.js"),
    blockedHouse: check("https://assets.lunarclientprod.com/banner.png"),
    blockedExtra: check("https://ads.example.com/pixel"),
    allowedApi: !check("https://api.lunarclientprod.com/v1/info"),
    allowedLogin: !check("https://login.live.com/GetCredentialType.srf?x=1"),
    allowedLookalike: !check("https://evil-overwolf.com/ok"),
    userCalled,
    cssInserted: globalThis.__css,
    jsExecuted: globalThis.__js,
  };
  setTimeout(() => {
    console.log(JSON.stringify(result));
    process.exit(0);
  }, 180);
}, 20);
`

const hookProbeElectronStubJS = `
const __origGet = process.getBuiltinModule && process.getBuiltinModule.bind(process);
const events = {};
let activeHandler = null;
const ses = {
  webRequest: {
    onBeforeRequest(filterOrFn, maybeFn) {
      activeHandler = typeof filterOrFn === "function" ? filterOrFn : maybeFn;
    }
  }
};
const wc = {
  isDestroyed: () => false,
  getURL: () => "file:///main.html",
  on(ev, fn) { if (ev === "dom-ready") this._domReady = fn; },
  insertCSS() { globalThis.__css++; return Promise.resolve("k"); },
  executeJavaScript() { globalThis.__js++; return Promise.resolve("armed"); },
};
globalThis.__css = 0;
globalThis.__js = 0;
globalThis.__ses = ses;
globalThis.__wc = wc;
globalThis.__getActiveHandler = () => activeHandler;
const app = {
  on(ev, fn) { (events[ev] ||= []).push(fn); },
  whenReady: () => Promise.resolve(),
};
globalThis.__fakeElectron = { app, session: { defaultSession: ses }, webContents: { getAllWebContents: () => [wc] } };
process.getBuiltinModule = (name) => {
  if (name === "electron") return globalThis.__fakeElectron;
  return __origGet ? __origGet(name) : undefined;
};
`

type hookProbeResult struct {
	ExecArgv         []string `json:"execArgv"`
	BlockedOverwolf  bool     `json:"blockedOverwolf"`
	BlockedHouse     bool     `json:"blockedHouse"`
	BlockedExtra     bool     `json:"blockedExtra"`
	AllowedApi       bool     `json:"allowedApi"`
	AllowedLogin     bool     `json:"allowedLogin"`
	AllowedLookalike bool     `json:"allowedLookalike"`
	UserCalled       int      `json:"userCalled"`
	CSSInserted      int      `json:"cssInserted"`
	JSExecuted       int      `json:"jsExecuted"`
}

func TestBuildMainHook_endToEndWithNodeInspectBrk(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}

	cfg := config.Load()
	if err := cfg.ResolvePort(); err != nil {
		t.Fatal(err)
	}

	runnerPath := filepath.Join(t.TempDir(), "runner.js")
	if err := os.WriteFile(runnerPath, []byte(hookProbeRunnerJS), 0o600); err != nil {
		t.Fatal(err)
	}

	hook, err := BuildMainHook([]string{"*.overwolf.com", "assets.lunarclientprod.com", "ads.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(node, fmt.Sprintf("--inspect-brk=127.0.0.1:%d", cfg.CDPPort), runnerPath)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited && cmd.Process != nil {
			if kerr := cmd.Process.Kill(); kerr != nil && !errors.Is(kerr, os.ErrProcessDone) {
				t.Errorf("kill node: %v", kerr)
			}
		}
	}()

	client := cdp.NewClient(cfg.CDPHost, cfg.CDPPort)
	target, err := client.WaitNodeTarget(5 * time.Second)
	if err != nil {
		t.Fatalf("WaitNodeTarget failed: %v (stderr=%s)", err, stderr.String())
	}
	if err := cdp.InspectAndResume(target.WebSocketDebuggerURL, hookProbeElectronStubJS+hook); err != nil {
		t.Fatalf("InspectAndResume failed: %v (stderr=%s)", err, stderr.String())
	}

	time.Sleep(150 * time.Millisecond)
	if _, err := client.ListTargets(); err == nil {
		t.Fatal("expected Node inspector to close after hook ran")
	}
	waited = true
	if err := cmd.Wait(); err != nil {
		t.Fatalf("node exited with error: %v (stderr=%s)", err, stderr.String())
	}
	assertHookProbeResult(t, stdout.Bytes())
}

func assertHookProbeResult(t *testing.T, raw []byte) {
	t.Helper()
	var got hookProbeResult
	if err := json.Unmarshal(bytes.TrimSpace(raw), &got); err != nil {
		t.Fatalf("bad JSON output %q: %v", string(raw), err)
	}
	if len(got.ExecArgv) != 0 {
		t.Fatalf("expected --inspect-brk stripped from execArgv, got %v", got.ExecArgv)
	}
	if !got.BlockedOverwolf || !got.BlockedHouse || !got.BlockedExtra {
		t.Fatalf("expected ad hosts blocked: %+v", got)
	}
	if !got.AllowedApi || !got.AllowedLogin || !got.AllowedLookalike {
		t.Fatalf("expected safe hosts allowed: %+v", got)
	}
	if got.UserCalled != 1 {
		t.Fatalf("expected chained login.live.com listener called once, got %d", got.UserCalled)
	}
	if got.CSSInserted < 1 || got.JSExecuted < 1 {
		t.Fatalf("expected insertCSS and executeJavaScript called: %+v", got)
	}
}
