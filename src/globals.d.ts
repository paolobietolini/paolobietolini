// The page creates `window.relayer` (see layouts/Base.astro) before the relayer script loads.
declare global {
  interface Window {
    relayer?: unknown[];
  }
}
export {};
