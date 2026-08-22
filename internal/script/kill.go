// Package script holds the page-side payload injected over CDP.
package script

// Kill strips launcher ads in any Lunar window (home, mission-control, satellite).
//
// Design goals for multi-machine use:
//   - No host paths, usernames, ports, or locales.
//   - Prefer structural signals (owadview, autoplay+loop video, ad iframes)
//     over exact pixel sizes (DPI / layout can shift boxes).
//   - Every CDP re-evaluate re-runs nuke() so late Overwolf fills still die.
//
// Windows covered: main.html, mission-control.html, satellite.html, and
// Overwolf adview/CMP pages that appear as separate CDP targets.
const Kill = `(function () {
  const MARK = "data-lunar-adblock";

  const hide = (el) => {
    if (!el || el.nodeType !== 1) return;
    try {
      if (el.getAttribute && el.getAttribute(MARK) === "1") {
        // still re-assert styles in case React overwrote them
      }
      el.style.setProperty("display", "none", "important");
      el.style.setProperty("visibility", "hidden", "important");
      el.style.setProperty("pointer-events", "none", "important");
      el.style.setProperty("opacity", "0", "important");
      el.style.setProperty("max-height", "0px", "important");
      el.style.setProperty("max-width", "0px", "important");
      el.style.setProperty("overflow", "hidden", "important");
      el.setAttribute(MARK, "1");
    } catch (e) {}
  };

  const rect = (el) => {
    try {
      return el.getBoundingClientRect();
    } catch (e) {
      return null;
    }
  };

  // Loose placement heuristics (OR of dimensions, not AND of exact sizes).
  // Mission Control top ~400x60, main ~400x600; home ~400x300; satellite ~160x600.
  const looksLikePlacement = (el) => {
    const r = rect(el);
    if (!r) return false;
    const w = r.width, h = r.height;
    if (w < 100 || h < 40) return false;
    if (w > 900 || h > 900) return false; // avoid nuking whole window chrome
    const near = (a, b, t) => Math.abs(a - b) <= t;
    const banner = h >= 40 && h <= 90 && w >= 200;          // MC top strip
    const tile = w >= 250 && w <= 450 && h >= 200 && h <= 700; // home / MC main
    const skyscraper = w >= 120 && w <= 200 && h >= 400;    // satellite
    const explore = near(w, 300, 40) && near(h, 300, 40);
    return banner || tile || skyscraper || explore;
  };

  const climb = (el, depth) => {
    let p = el;
    for (let i = 0; i < depth && p; i++) {
      if (looksLikePlacement(p)) hide(p);
      p = p.parentElement;
    }
    hide(el);
  };

  // Locale-agnostic: Lunar uses i18n key promotion.advertisement; English is
  // "Advertisement" but other languages differ, so also match role/structure.
  const adishText = (s) => {
    s = (s || "").toLowerCase();
    if (!s) return false;
    return (
      s.includes("advert") ||
      s.includes("annonc") || // fr/de stems
      s.includes("werbung") ||
      s.includes("publicid") ||
      s.includes("reklam") ||
      s.includes("sponsored") ||
      s.includes("promotion") ||
      s.includes("owad") ||
      s === "ad"
    );
  };

  const srcLooksRemoteCreative = (src) => {
    src = (src || "").toLowerCase();
    if (!src || src.startsWith("data:")) return false;
    return (
      src.startsWith("http://") ||
      src.startsWith("https://") ||
      src.startsWith("blob:") ||
      src.includes("media_asset") ||
      src.includes("/ads") ||
      src.includes("advert")
    );
  };

  const srcLooksAdFrame = (src) => {
    src = (src || "").toLowerCase();
    return (
      src.includes("overwolf") ||
      src.includes("owad") ||
      src.includes("adview") ||
      src.includes("doubleclick") ||
      src.includes("googlesyndication") ||
      src.includes("moatads") ||
      src.includes("/ad/") ||
      src.includes("ads.") ||
      src.includes("adserver")
    );
  };

  const nuke = () => {
    try {
      // 0) Overwolf monsdk "adview" document (Lunar 3.7+): the whole page is
      // an ad slot, so kill the container before any creative can load.
      const adContainer = document.getElementById && document.getElementById("adContainer");
      if (adContainer) hide(adContainer);

      // 1) Overwolf high-impact / performance hosts (all placements).
      document.querySelectorAll("owadview").forEach((n) => {
        hide(n);
        try { n.remove(); } catch (e) {}
        if (n.parentElement) climb(n.parentElement, 4);
      });

      // 2) Nested ad documents.
      document.querySelectorAll("iframe, embed, object, webview").forEach((n) => {
        const src = n.getAttribute("src") || n.src || "";
        if (srcLooksAdFrame(src) || looksLikePlacement(n)) {
          climb(n, 6);
        }
      });

      // 3) Standard React creatives: muted looping autoplay video.
      document.querySelectorAll("video").forEach((v) => {
        const auto = v.autoplay || v.hasAttribute("autoplay");
        const loop = v.loop || v.hasAttribute("loop");
        const muted = v.muted || v.hasAttribute("muted");
        if ((auto && loop) || (auto && muted) || looksLikePlacement(v)) {
          try {
            v.pause();
            v.removeAttribute("src");
            v.querySelectorAll("source").forEach((s) => s.removeAttribute("src"));
            if (v.load) v.load();
          } catch (e) {}
          climb(v, 6);
        }
      });

      // 4) Image creatives (alt from i18n or remote campaign URL).
      document.querySelectorAll("img").forEach((img) => {
        const alt = img.getAttribute("alt") || "";
        const aria = img.getAttribute("aria-label") || "";
        const src = img.getAttribute("src") || img.src || "";
        const labeled = adishText(alt) || adishText(aria);
        const remote = srcLooksRemoteCreative(src);
        if (labeled || (remote && looksLikePlacement(img)) || (remote && looksLikePlacement(img.parentElement))) {
          climb(img, 6);
        }
      });

      // 5) Cursor-pointer media wrappers used by the ad component (Je/styled div).
      document.querySelectorAll("div,section,aside").forEach((el) => {
        if (el.getAttribute(MARK) === "1") return;
        if (!looksLikePlacement(el)) return;
        const hasMedia = el.querySelector("video, owadview, iframe, img[src]");
        if (!hasMedia) return;
        // Only hide if it looks like a media tile, not a general panel with an icon.
        const videos = el.querySelectorAll("video").length;
        const ows = el.querySelectorAll("owadview").length;
        const iframes = el.querySelectorAll("iframe").length;
        const bigImgs = Array.from(el.querySelectorAll("img")).filter((img) => {
          const r = rect(img);
          return r && r.width >= 120 && r.height >= 40;
        }).length;
        if (videos || ows || iframes || bigImgs) {
          hide(el);
        }
      });
    } catch (e) {}
  };

  globalThis.__lunar_adblock_nuke = nuke;
  nuke();

  if (globalThis.__lunar_adblock_v1) {
    return "refreshed";
  }
  globalThis.__lunar_adblock_v1 = true;

  try {
    const ce = Document.prototype.createElement;
    Document.prototype.createElement = function (tag, opts) {
      if (String(tag).toLowerCase() === "owadview") tag = "div";
      return ce.call(this, tag, opts);
    };
  } catch (e) {}

  // Custom elements upgraded late (Overwolf).
  try {
    const co = Document.prototype.createElementNS;
    if (co) {
      Document.prototype.createElementNS = function (ns, tag, opts) {
        if (String(tag).toLowerCase() === "owadview") tag = "div";
        return co.call(this, ns, tag, opts);
      };
    }
  } catch (e) {}

  setInterval(nuke, 250);
  try {
    new MutationObserver(nuke).observe(document.documentElement, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ["src", "style", "class", "cid", "adstyle", "srcdoc"],
    });
  } catch (e) {}

  return "armed";
})();
`
