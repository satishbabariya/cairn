<script lang="ts">
  type Result = { path: string; line: number; column: number; snippet: string };

  let { input, endpoint }: { input: HTMLInputElement; endpoint: string } = $props();

  let results = $state<Result[]>([]);
  let pending = $state(false);
  let error = $state<string | null>(null);
  let controller: AbortController | null = null;
  let timer: ReturnType<typeof setTimeout> | null = null;

  function schedule() {
    if (timer) clearTimeout(timer);
    timer = setTimeout(run, 150);
  }

  async function run() {
    const q = input.value.trim();
    if (q.length < 2) {
      results = [];
      pending = false;
      error = null;
      return;
    }
    controller?.abort();
    controller = new AbortController();
    pending = true;
    error = null;
    try {
      const url = new URL(endpoint, location.origin);
      url.searchParams.set('q', q);
      const res = await fetch(url.toString(), { signal: controller.signal });
      const body = await res.json();
      results = body.results ?? [];
      if (body.error) error = body.error;
    } catch (e) {
      if ((e as Error).name !== 'AbortError') error = (e as Error).message;
    } finally {
      pending = false;
    }
  }

  $effect(() => {
    input.addEventListener('input', schedule);
    return () => input.removeEventListener('input', schedule);
  });
</script>

{#if pending}
  <p class="muted">Searching…</p>
{/if}
{#if error}
  <p class="search-error">{error}</p>
{/if}
{#if results.length > 0}
  <ol class="search-results live">
    {#each results as r}
      <li>
        <a href={`${location.pathname.replace(/\/\+search$/, '')}/+/HEAD/${r.path}#L${r.line}`}>
          <code>{r.path}</code>:<span class="muted">{r.line}</span>
        </a>
        <pre><code>{r.snippet}</code></pre>
      </li>
    {/each}
  </ol>
{/if}
