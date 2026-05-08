async function renderAll() {
  const inline = document.querySelectorAll<HTMLElement>('span.math.math-inline');
  const display = document.querySelectorAll<HTMLElement>('pre.math.math-display');
  if (inline.length === 0 && display.length === 0) return;
  const { default: katex } = await import('katex');
  for (const el of inline) {
    const src = el.dataset.math ?? el.textContent ?? '';
    try {
      el.innerHTML = katex.renderToString(src, { displayMode: false, throwOnError: false });
    } catch {
      // leave placeholder
    }
  }
  for (const el of display) {
    const src = el.dataset.math ?? el.textContent ?? '';
    try {
      el.innerHTML = katex.renderToString(src, { displayMode: true, throwOnError: false });
    } catch {
      // leave placeholder
    }
  }
}

renderAll();
