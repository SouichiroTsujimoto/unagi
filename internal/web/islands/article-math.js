import katex from "/static/vendor/katex/katex.mjs";

function renderMathElement(el) {
  if (!(el instanceof HTMLElement) || el.dataset.mathRendered === "1") return;
  const source = el.textContent ?? "";
  const displayMode = el.dataset.math === "display" || el.classList.contains("article-math-display");
  try {
    katex.render(source, el, {
      displayMode,
      throwOnError: false,
      strict: "ignore",
    });
    el.dataset.mathRendered = "1";
  } catch {
    // Keep raw TeX fallback visible if KaTeX fails unexpectedly.
  }
}

function renderMath(root = document) {
  root.querySelectorAll(".article-prose [data-math]").forEach(renderMathElement);
}

class ArticleMath extends HTMLElement {
  connectedCallback() {
    if (this._mounted) return;
    this._mounted = true;
    const root = this.closest("article") || document;
    renderMath(root);
  }
}

if (!customElements.get("article-math")) {
  customElements.define("article-math", ArticleMath);
}

// Module scripts in <head> are deferred; the article DOM is already parsed.
if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", () => renderMath(document), { once: true });
} else {
  renderMath(document);
}
