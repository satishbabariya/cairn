import { mount } from 'svelte';
import ThemeToggle from './theme-toggle.svelte';

// Mount one ThemeToggle into every element that opts in via data-island.
for (const el of document.querySelectorAll<HTMLElement>('[data-island="theme-toggle"]')) {
  mount(ThemeToggle, { target: el });
}
