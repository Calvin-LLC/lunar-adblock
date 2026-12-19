package script

import (
	"encoding/json"
	"fmt"
	"strings"
)

const hideCSS = `owadview,[data-lunar-adblock="1"]{` +
	`display:none!important;visibility:hidden!important;pointer-events:none!important;` +
	`opacity:0!important;max-height:0!important;max-width:0!important;overflow:hidden!important}`

const mainHookTemplate = `(function () {
  if (globalThis.__lunar_adblock_main) return "already-armed";
  globalThis.__lunar_adblock_main = true;

  if (Array.isArray(process.execArgv)) {
    for (let i = process.execArgv.length - 1; i >= 0; i--) {
      if (/^--inspect/.test(process.execArgv[i])) process.execArgv.splice(i, 1);
    }
  }

  const req =
    (process.mainModule && process.mainModule.require && process.mainModule.require.bind(process.mainModule)) ||
    (process.getBuiltinModule && process.getBuiltinModule("module").createRequire(process.execPath)) ||
    (typeof require === "function" ? require : null);
  const electron = (process.getBuiltinModule && process.getBuiltinModule("electron")) || (req && req("electron"));
  const inspector = (process.getBuiltinModule && process.getBuiltinModule("inspector")) || (req && req("inspector"));
  if (!electron || !electron.app) throw new Error("electron module unavailable");

  const { app, session, webContents } = electron;
  const HOSTS = __HOSTS__;
  const HIDE_CSS = __CSS__;
  const KILL_JS = __KILL__;

  const exactHosts = new Set();
  const suffixHosts = [];
  for (let i = 0; i < HOSTS.length; i++) {
    const raw = String(HOSTS[i] || "").trim().toLowerCase();
    if (!raw) continue;
    if (raw.startsWith("*.")) {
      const base = raw.slice(2);
      if (base) {
        exactHosts.add(base);
        suffixHosts.push("." + base);
      }
    } else {
      exactHosts.add(raw);
    }
  }

  const isBlockedURL = (raw) => {
    try {
      const u = new URL(raw);
      if (u.protocol !== "http:" && u.protocol !== "https:") return false;
      const h = u.hostname.toLowerCase();
      if (exactHosts.has(h)) return true;
      for (let i = 0; i < suffixHosts.length; i++) {
        if (h.endsWith(suffixHosts[i])) return true;
      }
    } catch (e) {}
    return false;
  };

  const patternToRegex = (pat) => {
    if (pat === "<all_urls>") return /^https?:\/\//i;
    const esc = String(pat).replace(/[.+?^${}()|[\]\\]/g, "\\$&").replace(/\*/g, ".*");
    return new RegExp("^" + esc + "$", "i");
  };

  const matchesFilter = (filter, url) => {
    if (!filter || !Array.isArray(filter.urls) || filter.urls.length === 0) return true;
    for (let i = 0; i < filter.urls.length; i++) {
      if (patternToRegex(filter.urls[i]).test(url)) return true;
    }
    return false;
  };

  const hookedSessions = new WeakSet();
  const hookSession = (ses) => {
    if (!ses || !ses.webRequest || hookedSessions.has(ses)) return;
    hookedSessions.add(ses);

    const origOnBeforeRequest = ses.webRequest.onBeforeRequest.bind(ses.webRequest);
    let userFilter = null;
    let userListener = null;

    const combined = (details, callback) => {
      if (isBlockedURL(details.url)) {
        callback({ cancel: true });
        return;
      }
      if (userListener && matchesFilter(userFilter, details.url)) {
        userListener(details, callback);
        return;
      }
      callback({ cancel: false });
    };

    ses.webRequest.onBeforeRequest = (filterOrListener, maybeListener) => {
      if (typeof filterOrListener === "function") {
        userFilter = null;
        userListener = filterOrListener;
      } else if (filterOrListener === null) {
        userFilter = null;
        userListener = null;
      } else {
        userFilter = filterOrListener || null;
        userListener = typeof maybeListener === "function" ? maybeListener : null;
      }
      return origOnBeforeRequest(combined);
    };

    try {
      origOnBeforeRequest(combined);
    } catch (e) {}
  };

  const hookedWCs = new WeakSet();
  const applyWC = (wc) => {
    if (!wc || wc.isDestroyed()) return;
    const url = (wc.getURL() || "").toLowerCase();
    if (!url || url.startsWith("devtools://") || url.startsWith("chrome://")) return;
    try { wc.insertCSS(HIDE_CSS).catch(() => {}); } catch (e) {}
    try { wc.executeJavaScript(KILL_JS, true).catch(() => {}); } catch (e) {}
  };

  const attachWC = (wc) => {
    if (!wc || hookedWCs.has(wc)) return;
    hookedWCs.add(wc);
    wc.on("dom-ready", () => applyWC(wc));
    applyWC(wc);
  };

  app.on("session-created", (ses) => {
    try { hookSession(ses); } catch (e) {}
  });
  app.on("web-contents-created", (_, wc) => {
    try { attachWC(wc); } catch (e) {}
  });
  app.whenReady().then(() => {
    try { hookSession(session.defaultSession); } catch (e) {}
    try {
      if (webContents && webContents.getAllWebContents) {
        webContents.getAllWebContents().forEach(attachWC);
      }
    } catch (e) {}
  });

  setTimeout(() => {
    try {
      if (inspector && typeof inspector.close === "function") inspector.close();
    } catch (e) {}
  }, 50);

  return "armed";
})();`

func BuildMainHook(hosts []string) (string, error) {
	hostsJSON, err := json.Marshal(hosts)
	if err != nil {
		return "", fmt.Errorf("encode blocked hosts: %w", err)
	}
	cssJSON, err := json.Marshal(hideCSS)
	if err != nil {
		return "", fmt.Errorf("encode hide CSS: %w", err)
	}
	killJSON, err := json.Marshal(Kill)
	if err != nil {
		return "", fmt.Errorf("encode cleanup script: %w", err)
	}
	r := strings.NewReplacer("__HOSTS__", string(hostsJSON), "__CSS__", string(cssJSON), "__KILL__", string(killJSON))
	return r.Replace(mainHookTemplate), nil
}
