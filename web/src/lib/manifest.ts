// Re-exported island registry. Plan 01 ships only the theme-toggle island;
// later plans add keyboard-palette, hover-blame, range-link, mermaid, etc.
export const islands = ['theme-toggle'] as const;
export type IslandName = (typeof islands)[number];
