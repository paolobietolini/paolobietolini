// Tells the relayer data layer that a page was viewed. Nothing leaves the browser.
// relayer.min.js loads async, so queue on a plain array if it is not there yet.
window.relayer = window.relayer || [];

const hash = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(window.location.pathname));

relayer.push({
  event: "pageView",
  page: {
    type: "",
    title: document.title.match(/^([^·]+)/)[0].trim(),
    language: document.documentElement.lang,
    pageId: Array.from(new Uint8Array(hash)).map((b) => b.toString(16).padStart(2, "0")).join(""),
  },
});
