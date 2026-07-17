// Package script holds the page-side payload injected over CDP.
package script

// Kill is an idempotent IIFE that neuters launcher/Overwolf ad DOM.
//
// It runs in the page context (not Node). Re-evaluating is safe: the
// __lunar_adblock_v1 guard makes later injects no-ops.
//
// Strategy (intentionally UI-level, not asar patching):
//   - remove/hide owadview custom elements
//   - hide image/video creatives matching known alts and placement sizes
//   - block future document.createElement("owadview")
//   - MutationObserver + interval so React re-renders stay clean
const Kill = `(function(){
  if (globalThis.__lunar_adblock_v1) return "already";
  globalThis.__lunar_adblock_v1 = true;

  const hide = (el) => {
    if (!el || !el.style) return;
    el.style.setProperty("display", "none", "important");
    el.style.setProperty("visibility", "hidden", "important");
    el.style.setProperty("pointer-events", "none", "important");
    el.style.setProperty("max-height", "0", "important");
    el.style.setProperty("max-width", "0", "important");
    el.style.setProperty("overflow", "hidden", "important");
    try { el.setAttribute("data-lunar-adblock", "1"); } catch (e) {}
  };

  const nuke = () => {
    try {
      document.querySelectorAll("owadview").forEach((n) => {
        hide(n);
        try { n.remove(); } catch (e) {}
      });

      document.querySelectorAll("img").forEach((img) => {
        const alt = (img.getAttribute("alt") || "").toLowerCase();
        if (!(alt.includes("advert") || alt.includes("promotion"))) return;
        hide(img);
        let p = img.parentElement;
        for (let i = 0; i < 4 && p; i++, p = p.parentElement) {
          const r = p.getBoundingClientRect && p.getBoundingClientRect();
          if (!r) continue;
          const w = Math.round(r.width), h = Math.round(r.height);
          // Lunar placement sizes observed in the launcher UI.
          if (w === 400 || w === 300 || w === 160 || h === 300 || h === 60 || h === 600) {
            hide(p);
          }
        }
      });

      document.querySelectorAll("video[autoplay][loop]").forEach((v) => {
        const p = v.parentElement;
        if (!p) return;
        const r = p.getBoundingClientRect && p.getBoundingClientRect();
        if (!r) return;
        const w = Math.round(r.width), h = Math.round(r.height);
        if ([400, 300, 160].includes(w) || [300, 60, 600].includes(h)) {
          hide(p);
          hide(v);
          try { v.pause(); v.removeAttribute("src"); v.load && v.load(); } catch (e) {}
        }
      });
    } catch (e) {}
  };

  try {
    const ce = Document.prototype.createElement;
    Document.prototype.createElement = function (tag, opts) {
      if (String(tag).toLowerCase() === "owadview") tag = "div";
      return ce.call(this, tag, opts);
    };
  } catch (e) {}

  nuke();
  setInterval(nuke, 350);
  try {
    new MutationObserver(nuke).observe(document.documentElement, {
      childList: true,
      subtree: true,
    });
  } catch (e) {}
  return "armed";
})();
`
