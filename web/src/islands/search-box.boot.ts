import { mount } from 'svelte';
import SearchBox from './search-box.svelte';

for (const el of document.querySelectorAll<HTMLInputElement>('input[data-island="search-box"]')) {
  const endpoint = el.dataset.endpoint ?? '';
  const target = document.createElement('div');
  // Replace the inert <div class="search-live"> placeholder with the island's
  // mount target, keeping the static-rendered results below intact for
  // browsers without JS or for the initial paint.
  const live = document.querySelector('.search-live');
  if (live) live.replaceWith(target);
  mount(SearchBox, { target, props: { input: el, endpoint } });
}
