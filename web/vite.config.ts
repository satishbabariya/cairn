import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { resolve } from 'node:path';
import { readdirSync } from 'node:fs';

const islandsDir = resolve(__dirname, 'src/islands');
const islands = readdirSync(islandsDir)
  .filter((f) => f.endsWith('.boot.ts'))
  .reduce<Record<string, string>>((acc, f) => {
    const name = f.replace(/\.boot\.ts$/, '');
    acc[`islands/${name}`] = resolve(islandsDir, f);
    return acc;
  }, {});

export default defineConfig({
  plugins: [svelte()],
  build: {
    outDir: resolve(__dirname, '../build/dist'),
    emptyOutDir: true,
    manifest: 'manifest.json',
    rollupOptions: {
      input: {
        ...islands,
        'cairn.css': resolve(__dirname, 'src/cairn.css'),
        'katex.css': resolve(__dirname, 'node_modules/katex/dist/katex.min.css'),
      },
      output: {
        entryFileNames: '[name].js',
        chunkFileNames: 'chunks/[name]-[hash].js',
        assetFileNames: '[name][extname]',
      },
    },
  },
});
