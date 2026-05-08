async function renderAll() {
  const targets = document.querySelectorAll<HTMLElement>('pre.mermaid');
  if (targets.length === 0) return;
  const mermaid = (await import('mermaid')).default;
  mermaid.initialize({ startOnLoad: false, theme: 'default' });
  for (const el of targets) {
    const src = el.textContent ?? '';
    const id = `mermaid-${Math.random().toString(36).slice(2, 9)}`;
    try {
      const { svg } = await mermaid.render(id, src.trim());
      el.outerHTML = `<figure class="mermaid">${svg}</figure>`;
    } catch (err) {
      el.classList.add('mermaid-error');
      el.textContent = `mermaid render failed: ${(err as Error).message}`;
    }
  }
}

renderAll();
