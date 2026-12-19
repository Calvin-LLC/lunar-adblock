package script

const Kill = `(function () {
  const MARK = "data-lunar-adblock";
  const STYLE_ID = "lunar-adblock-style";
  const NOT_MARKED = ':not([' + MARK + '="1"])';
  const MEDIA_SEL =
    "iframe" + NOT_MARKED +
    ",embed" + NOT_MARKED +
    ",object" + NOT_MARKED +
    ",webview" + NOT_MARKED;
  const VIDEO_SEL = "video" + NOT_MARKED;
  const IMG_SEL = "img" + NOT_MARKED;

  const ensureStyle = () => {
    try {
      if (document.getElementById && document.getElementById(STYLE_ID)) return;
      const parent = document.head || document.documentElement;
      if (!parent || !document.createElement) return;
      const st = document.createElement("style");
      st.id = STYLE_ID;
      st.textContent =
        "owadview,[" + MARK + '="1"]{' +
        "display:none!important;visibility:hidden!important;" +
        "pointer-events:none!important;opacity:0!important;" +
        "max-height:0!important;max-width:0!important;overflow:hidden!important}";
      parent.appendChild(st);
    } catch (e) {}
  };

  const isMarked = (el) => !el || el.nodeType !== 1 || el.getAttribute(MARK) === "1";

  const hide = (el) => {
    if (isMarked(el)) return;
    try {
      el.setAttribute(MARK, "1");
      if (el.style && el.style.setProperty) {
        el.style.setProperty("display", "none", "important");
      }
    } catch (e) {}
  };

  const adishText = (s) => {
    if (!s) return false;
    s = s.toLowerCase();
    return (
      s.includes("advert") ||
      s.includes("annonc") ||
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
    if (!src) return false;
    src = src.toLowerCase();
    if (src.startsWith("data:")) return false;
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
    if (!src) return false;
    src = src.toLowerCase();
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

  const isContainerTag = (el) => {
    const t = el && el.tagName;
    return t === "DIV" || t === "SECTION" || t === "ASIDE";
  };

  const nuke = () => {
    try {
      ensureStyle();

      const rects = new Map();
      const getRect = (el) => {
        if (!el || el.nodeType !== 1) return null;
        if (rects.has(el)) return rects.get(el);
        let r = null;
        try {
          r = el.getBoundingClientRect();
        } catch (e) {}
        rects.set(el, r);
        return r;
      };

      const looksLikePlacement = (el) => {
        const r = getRect(el);
        if (!r) return false;
        const w = r.width, h = r.height;
        if (w < 100 || h < 40 || w > 900 || h > 900) return false;
        const banner = h >= 40 && h <= 90 && w >= 200;
        const tile = w >= 250 && w <= 450 && h >= 200 && h <= 700;
        const skyscraper = w >= 120 && w <= 200 && h >= 400;
        const explore = Math.abs(w - 300) <= 40 && Math.abs(h - 300) <= 40;
        return banner || tile || skyscraper || explore;
      };

      const toHide = new Set();
      const toRemove = [];
      const videosToKill = [];
      const checkedContainers = new Set();

      const markClimb = (el, depth) => {
        let p = el;
        for (let i = 0; i < depth && p; i++) {
          if (!isMarked(p) && looksLikePlacement(p)) toHide.add(p);
          p = p.parentElement;
        }
        if (!isMarked(el)) toHide.add(el);
      };

      const markMediaAncestors = (el) => {
        let p = el.parentElement;
        while (p && p.nodeType === 1) {
          if (checkedContainers.has(p)) break;
          checkedContainers.add(p);
          if (isContainerTag(p) && !isMarked(p) && looksLikePlacement(p)) {
            toHide.add(p);
          }
          p = p.parentElement;
        }
      };

      const adContainer = document.getElementById && document.getElementById("adContainer");
      if (adContainer && !isMarked(adContainer)) toHide.add(adContainer);

      const ows = document.querySelectorAll("owadview");
      for (let i = 0; i < ows.length; i++) {
        const n = ows[i];
        toHide.add(n);
        toRemove.push(n);
        if (n.parentElement) markClimb(n.parentElement, 4);
        markMediaAncestors(n);
      }

      const frames = document.querySelectorAll(MEDIA_SEL);
      for (let i = 0; i < frames.length; i++) {
        const n = frames[i];
        const src = n.getAttribute("src") || n.src || "";
        if (srcLooksAdFrame(src) || looksLikePlacement(n)) {
          markClimb(n, 6);
        }
        if (n.tagName === "IFRAME") markMediaAncestors(n);
      }

      const videos = document.querySelectorAll(VIDEO_SEL);
      for (let i = 0; i < videos.length; i++) {
        const v = videos[i];
        const auto = v.autoplay || v.hasAttribute("autoplay");
        const loop = v.loop || v.hasAttribute("loop");
        const muted = v.muted || v.hasAttribute("muted");
        if ((auto && loop) || (auto && muted) || looksLikePlacement(v)) {
          videosToKill.push(v);
          markClimb(v, 6);
        }
        markMediaAncestors(v);
      }

      const imgs = document.querySelectorAll(IMG_SEL);
      for (let i = 0; i < imgs.length; i++) {
        const img = imgs[i];
        const alt = img.getAttribute("alt") || "";
        const aria = img.getAttribute("aria-label") || "";
        const src = img.getAttribute("src") || img.src || "";
        const labeled = adishText(alt) || adishText(aria);
        const remote = srcLooksRemoteCreative(src);
        if (labeled || (remote && (looksLikePlacement(img) || looksLikePlacement(img.parentElement)))) {
          markClimb(img, 6);
        }
        const r = getRect(img);
        if (r && r.width >= 120 && r.height >= 40) {
          markMediaAncestors(img);
        }
      }

      for (let i = 0; i < videosToKill.length; i++) {
        const v = videosToKill[i];
        try {
          v.pause();
          v.removeAttribute("src");
          const sources = v.querySelectorAll("source");
          for (let j = 0; j < sources.length; j++) sources[j].removeAttribute("src");
          if (v.load) v.load();
        } catch (e) {}
      }

      toHide.forEach(hide);

      for (let i = 0; i < toRemove.length; i++) {
        try {
          toRemove[i].remove();
        } catch (e) {}
      }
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
      if (typeof tag === "string" && tag.length === 8 && tag.toLowerCase() === "owadview") tag = "div";
      return ce.call(this, tag, opts);
    };
  } catch (e) {}

  try {
    const co = Document.prototype.createElementNS;
    if (co) {
      Document.prototype.createElementNS = function (ns, tag, opts) {
        if (typeof tag === "string" && tag.length === 8 && tag.toLowerCase() === "owadview") tag = "div";
        return co.call(this, ns, tag, opts);
      };
    }
  } catch (e) {}

  let timer = 0;
  const schedule = (delay) => {
    if (timer) return;
    timer = setTimeout(() => {
      timer = 0;
      if (!document.hidden) nuke();
    }, delay);
  };

  setInterval(() => {
    if (!document.hidden) schedule(0);
  }, 3000);

  try {
    if (document.addEventListener) {
      document.addEventListener("visibilitychange", () => {
        if (!document.hidden) schedule(0);
      }, { passive: true });
    }
  } catch (e) {}

  try {
    const root = document.documentElement;
    if (root) {
      new MutationObserver((records) => {
        for (let i = 0; i < records.length; i++) {
          const rec = records[i];
          if (rec.type === "childList") {
            const added = rec.addedNodes;
            for (let j = 0; j < added.length; j++) {
              const n = added[j];
              if (n.nodeType === 1 && n.id !== STYLE_ID && n.getAttribute(MARK) !== "1") {
                schedule(120);
                return;
              }
            }
          } else if (
            rec.type === "attributes" &&
            rec.target &&
            rec.target.nodeType === 1 &&
            rec.target.getAttribute(MARK) !== "1"
          ) {
            schedule(120);
            return;
          }
        }
      }).observe(root, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ["src", "class", "cid", "adstyle", "srcdoc"],
      });
    }
  } catch (e) {}

  return "armed";
})();
`
