import { createApp } from "vue";
import App from "./App.vue";
import i18n from "./plugins/i18n";
import pinia from "./plugins/pinia";
import vuetify from "./plugins/vuetify";
import router from "./router";
import { createManager } from '@vue-youtube/core';

// Import global styles
import "@mdi/font/css/materialdesignicons.css";
import "vuetify/styles";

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
app.use(createManager());

app.mount("#app");
