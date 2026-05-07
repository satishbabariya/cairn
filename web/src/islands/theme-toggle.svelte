<script lang="ts">
  let theme = $state<'light' | 'dark'>(
    document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light',
  );

  function toggle() {
    theme = theme === 'dark' ? 'light' : 'dark';
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem('cairn-theme', theme);
    } catch {
      // private mode / disabled storage — ignore
    }
  }
</script>

<button type="button" onclick={toggle} aria-label="Toggle theme">
  {theme === 'dark' ? '☀' : '☾'}
</button>

<style>
  button {
    background: transparent;
    border: 1px solid currentColor;
    border-radius: 4px;
    padding: 0.125rem 0.5rem;
    cursor: pointer;
    font: inherit;
    color: inherit;
  }
</style>
