package script

// AutoLaunch clicks the Launchpad "LAUNCH GAME" button as soon as it becomes
// enabled, and again after a crash returns the launcher to its Launchpad
// state. Injected alongside Kill when --auto-launch (or LUNAR_AUTOLAUNCH=1) is
// set.
//
// Why DOM-level clicking instead of synthetic mouse input:
//   - Element.click() bypasses visual occlusion, so a "Game Crashed" or update
//     modal covering the button does NOT block the launch - the button handler
//     still fires. Coordinate-based synthetic clicks would land in the modal.
//   - No dependency on window position, DPI, or launcher tab layout.
//
// The script self-guards:
//   - No-op on pages that do not contain a LAUNCH GAME button (Mission
//     Control, satellite windows, ad iframes).
//   - Cooldown (COOLDOWN_MS) prevents a hot double-click that Lunar might
//     interpret as a second launch request while the first is still spinning
//     up the JVM.
//   - Skips disabled/hidden buttons so it does not click while the game is
//     starting or already up (the button is normally hidden in those states).
const AutoLaunch = `(function () {
  const COOLDOWN_MS = 20000;

  if (globalThis.__lunar_autolaunch_v1) {
    if (globalThis.__lunar_autolaunch_tick) {
      try { globalThis.__lunar_autolaunch_tick(); } catch (e) {}
    }
    return "refreshed";
  }
  globalThis.__lunar_autolaunch_v1 = true;
  globalThis.__lunar_autolaunch_lastClickTs = 0;

  const isDisabled = (el) => {
    if (!el || el.nodeType !== 1) return true;
    if (el.disabled) return true;
    if (el.getAttribute && el.getAttribute("aria-disabled") === "true") return true;
    try {
      const cs = getComputedStyle(el);
      if (cs.display === "none" || cs.visibility === "hidden") return true;
      if (parseFloat(cs.opacity || "1") < 0.3) return true;
      if (cs.pointerEvents === "none") return true;
    } catch (e) {}
    return false;
  };

  const hasSize = (el) => {
    try {
      const r = el.getBoundingClientRect();
      return r.width >= 20 && r.height >= 20;
    } catch (e) {
      return false;
    }
  };

  // Walk text nodes under body once; text-based detection is locale-fragile
  // but Lunar's Launchpad CTA is English-uppercase "LAUNCH GAME" across
  // languages today. Accept plain "LAUNCH" as fallback for future variants.
  const findLaunchButton = () => {
    if (!document || !document.body) return null;
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT, null);
    let node;
    while ((node = walker.nextNode())) {
      const t = (node.nodeValue || "").trim().toUpperCase();
      if (t !== "LAUNCH GAME" && t !== "LAUNCH") continue;

      // Climb to the nearest thing that looks like a click target. Lunar's
      // button is a styled div, not a <button>, so we accept role=button,
      // onclick, tag=BUTTON, or a class name containing "launch".
      let el = node.parentElement;
      let clickable = null;
      for (let i = 0; i < 6 && el; i++) {
        const cls = (el.className && typeof el.className === "string") ? el.className.toLowerCase() : "";
        if (el.onclick ||
            el.tagName === "BUTTON" ||
            (el.getAttribute && el.getAttribute("role") === "button") ||
            cls.indexOf("launch") !== -1) {
          clickable = el;
          break;
        }
        el = el.parentElement;
      }
      const target = clickable || node.parentElement;
      if (target && !isDisabled(target) && hasSize(target)) return target;
    }
    return null;
  };

  // element.click() bypasses trusted-event checks and visual occlusion, so a
  // crash-report or update modal on top of the button does not block us. If
  // Lunar ever gates the launcher on trusted events, escalate to CDP
  // Input.dispatchMouseEvent from Go.
  const fireClick = (btn) => {
    try {
      btn.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, cancelable: true, pointerType: "mouse", button: 0 }));
    } catch (e) {}
    try {
      btn.dispatchEvent(new MouseEvent("mousedown", { bubbles: true, cancelable: true, button: 0 }));
    } catch (e) {}
    try {
      btn.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, cancelable: true, pointerType: "mouse", button: 0 }));
    } catch (e) {}
    try {
      btn.dispatchEvent(new MouseEvent("mouseup", { bubbles: true, cancelable: true, button: 0 }));
    } catch (e) {}
    try {
      btn.click();
    } catch (e) {}
  };

  const tick = () => {
    const now = Date.now();
    if (now - globalThis.__lunar_autolaunch_lastClickTs < COOLDOWN_MS) return;
    const btn = findLaunchButton();
    if (!btn) return;
    globalThis.__lunar_autolaunch_lastClickTs = now;
    fireClick(btn);
    try { console.log("[lunar-autolaunch] clicked LAUNCH GAME"); } catch (e) {}
  };
  globalThis.__lunar_autolaunch_tick = tick;

  const start = () => {
    tick();
    setInterval(tick, 1000);
    try {
      new MutationObserver(tick).observe(document.documentElement, {
        childList: true, subtree: true, attributes: true,
        attributeFilter: ["disabled", "aria-disabled", "style", "class"],
      });
    } catch (e) {}
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start, { once: true });
  } else {
    start();
  }

  return "armed";
})();
`
