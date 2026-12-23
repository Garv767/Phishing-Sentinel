/**
 * Sentinel Suite: On-device feature extraction.
 *
 * Mirrors ml-service/src/preprocess.py so the SAME 16 features the model was
 * trained on are computed locally, in the browser, from the live DOM + URL.
 * This lets the extension send only a small numeric feature vector to the
 * server instead of the raw page HTML. See PRIVACY.md.
 *
 * Exposes a global `SentinelFeatures.extract()` for the content script.
 */
(function () {
  const SENSITIVE_WORDS = [
    "login", "secure", "account", "update", "bank", "verify", "webscr", "signin",
  ];

  // Shannon entropy — same formula as preprocess.calculate_entropy.
  function calculateEntropy(text) {
    if (!text) return 0;
    const counts = {};
    for (const ch of text) counts[ch] = (counts[ch] || 0) + 1;
    let entropy = 0;
    const len = text.length;
    for (const key in counts) {
      const p = counts[key] / len;
      entropy -= p * Math.log2(p);
    }
    return entropy;
  }

  function extractUrlFeatures(url, hostname) {
    const lower = url.toLowerCase();
    const parts = hostname ? hostname.split(".") : [];
    const query = url.includes("?") ? url.split("?")[1].split("#")[0] : "";

    return {
      url_length: url.length,
      has_ip: /\d+\.\d+\.\d+\.\d+/.test(url) ? 1 : 0,
      has_at_symbol: url.includes("@") ? 1 : 0,
      num_hyphens: (url.match(/-/g) || []).length,
      num_subdomains: parts.length > 2 ? parts.length - 2 : 0,
      url_entropy: calculateEntropy(url),
      num_digits: (url.match(/\d/g) || []).length,
      num_parameters: query ? query.split("&").length : 0,
      has_sensitive_words: SENSITIVE_WORDS.some((w) => lower.includes(w)) ? 1 : 0,
    };
  }

  function extractDomFeatures(doc, hostname) {
    const features = {
      has_password_field: 0,
      has_hidden_iframe: 0,
      suspicious_form_action: 0,
      script_to_content_ratio: 0.0,
      external_link_ratio: 0.0,
      empty_links_ratio: 0.0,
      num_input_fields: 0,
    };

    try {
      const inputs = doc.querySelectorAll("input");
      features.num_input_fields = inputs.length;
      if (doc.querySelector('input[type="password"]')) {
        features.has_password_field = 1;
      }

      for (const form of doc.querySelectorAll("form")) {
        const action = (form.getAttribute("action") || "").toLowerCase();
        if (action.startsWith("http") && !action.includes(hostname)) {
          features.suspicious_form_action = 1;
          break;
        }
      }

      for (const iframe of doc.querySelectorAll("iframe")) {
        const style = (iframe.getAttribute("style") || "").toLowerCase();
        if (style.includes("visibility:hidden") || style.includes("display:none")) {
          features.has_hidden_iframe = 1;
          break;
        }
      }

      // textContent includes text inside <script> nodes, matching BeautifulSoup
      // get_text(); script_length is the summed text of <script> elements.
      const textLength = (doc.documentElement.textContent || "").length;
      let scriptLength = 0;
      for (const s of doc.querySelectorAll("script")) {
        scriptLength += (s.textContent || "").length;
      }
      if (textLength > 0) {
        features.script_to_content_ratio = scriptLength / textLength;
      }

      const anchors = doc.querySelectorAll("a[href]");
      const totalLinks = anchors.length;
      let external = 0;
      let empty = 0;
      for (const a of anchors) {
        const href = (a.getAttribute("href") || "").toLowerCase();
        if (href.startsWith("http") && !href.includes(hostname)) {
          external += 1;
        } else if (href === "#" || href.startsWith("javascript:")) {
          empty += 1;
        }
      }
      if (totalLinks > 0) {
        features.external_link_ratio = external / totalLinks;
        features.empty_links_ratio = empty / totalLinks;
      }
    } catch (e) {
      // Fall through with zeroed defaults, matching the Python pipeline.
    }

    return features;
  }

  /**
   * Extract the full 16-feature vector from the live page.
   * Returns { url, host, features } — no raw DOM or page text.
   */
  function extract() {
    const url = window.location.href;
    const hostname = window.location.hostname;
    const urlFeats = extractUrlFeatures(url, hostname);
    const domFeats = extractDomFeatures(document, hostname);
    return {
      url,
      host: hostname,
      features: { ...urlFeats, ...domFeats },
    };
  }

  window.SentinelFeatures = { extract, calculateEntropy };
})();
