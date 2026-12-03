import { createApp } from "vue";
import App from "./App.vue";
import i18n from "./plugins/i18n";
import pinia from "./plugins/pinia";
import vuetify from "./plugins/vuetify";
import head from "./plugins/head";
import reveal from "./plugins/reveal";
import router from "./router";
import { createManager } from '@vue-youtube/core';

// MDI font, woff2 only. The stock @mdi/font CSS declares eot, ttf, woff and
// woff2 @font-face rules, so Vite copies ~3.6 MB of font files into every
// production build even though only woff2 is needed. This keeps the same
// glyphs and font-family while shipping one 403 kB file.
import "./assets/css/mdi-woff2-only.css";
import "vuetify/styles";
import "./styles/index.scss";

// The public site is nature-green/light; the admin area is dark. The route
// shell (App.vue) picks the Vuetify theme and mirrors it onto the document's
// data-theme attribute, which drives the CSS custom-property blocks in
// styles/_themes.scss. Boot with the light defaults so the first paint of a
// public route is never dark.
if (typeof document !== "undefined") {
  document.documentElement.setAttribute("data-theme", "light");
}

// Centralized global error handling

// Handle unhandled promise rejections
window.addEventListener("unhandledrejection", (event) => {
  console.error(
    "[GLOBAL ERROR] Unhandled Promise Rejection:",
    event.reason
  );
  // Log to external service in production (e.g., Sentry)
  if (import.meta.env.PROD) {
    // TODO: Add external logging service integration
  }
  // Prevent default to avoid console spam in production
  event.preventDefault();
});

// Handle uncaught errors
window.addEventListener("error", (event) => {
  if (!event.error) return;
  console.error("[GLOBAL ERROR] Uncaught Error:", event.error);
  // Log to external service in production
  if (import.meta.env.PROD) {
    // TODO: Add external logging service integration
  }
});

const app = createApp(App);

// Configure Vue error handler for component errors
app.config.errorHandler = (err, instance, info) => {
  console.error("[VUE ERROR]", err, "Component:", instance, "Info:", info);
  // Log to external service in production
  if (import.meta.env.PROD) {
    // TODO: Add external logging service integration
  }
};

// Global warning handler
app.config.warnHandler = (msg, instance, trace) => {
  if (import.meta.env.DEV) {
    console.warn("[VUE WARNING]", msg, "Trace:", trace);
  }
};

app.use(pinia);
app.use(router);
app.use(vuetify);
app.use(i18n);
app.use(head);
app.use(reveal);
app.use(createManager());

app.mount("#app");
