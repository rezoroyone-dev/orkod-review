import vue from '@vitejs/plugin-vue';
import { fileURLToPath, URL } from 'node:url';
import { defineConfig } from 'vite';
import { VitePWA } from 'vite-plugin-pwa';
import vuetify, { transformAssetUrls } from 'vite-plugin-vuetify';

export default defineConfig({
    server: {
      allowedHosts: ['www.orkodcenter.local','www.orkodcenter.com', 'orkodcenter.local', 'orkodcenter.com','localhost'],
      // Same-origin API during dev: the browser calls /api and Vite proxies it to
      // the backend container, mirroring production (Caddy /api -> app:9091).
      proxy: {
        '/api': {
          target: process.env.VITE_DEV_API_TARGET || 'http://app:9091',
          changeOrigin: true,
        },
      },
  },
  plugins: [
    vue({
      template: { transformAssetUrls }
    }),
    vuetify({
      autoImport: true,
    }),
    VitePWA({
      registerType: 'autoUpdate',
      includeAssets: ['favicon.ico', 'apple-touch-icon.png', 'mask-icon.svg'],
      manifest: {
        name: 'Orkod',
        short_name: 'Orkod',
        description: 'Orkod — pranic healing and complementary wellness',
        theme_color: '#214B35',
        background_color: '#F7FAF5',
        display: 'standalone',
        orientation: 'portrait',
        scope: '/',
        start_url: '/',
        icons: [
          {
            src: 'pwa-192x192.png',
            sizes: '192x192',
            type: 'image/png'
          },
          {
            src: 'pwa-512x512.png',
            sizes: '512x512',
            type: 'image/png'
          },
          {
            src: 'pwa-512x512.png',
            sizes: '512x512',
            type: 'image/png',
            purpose: 'any maskable'
          }
        ]
      },
      workbox: {
        globPatterns: ['**/*.{js,css,html,ico,png,jpg,svg,woff2}'],
        globIgnores: [
          // Source/original images — not needed at runtime.
          '**/images/nature/_originals/**',
          // Large hero PNGs (2.3 MB, 2.3 MB, 1.5 MB) are NOT referenced by any
          // component — Vue uses the WebP/AVIF <source> variants instead.
          // Precaching them wastes ~6 MB of PWA storage for no benefit.
          '**/images/nature/01-orkod-home-hero-waterfall-lotus-garden.png',
          '**/images/nature/02-orkod-book-section-pond-golden-hour.png',
          '**/images/nature/03-orkod-supporting-botanical-waves.png',
        ],
        // The language-gate nature photo (2.37 MB) must be precached so the
        // first screen renders offline without a flash of background.
        maximumFileSizeToCacheInBytes: 3 * 1024 * 1024,
        runtimeCaching: [
          {
            urlPattern: /^https:\/\/api\./i,
            handler: 'NetworkFirst',
            options: {
              cacheName: 'api-cache',
              expiration: {
                maxEntries: 100,
                maxAgeSeconds: 60 * 60 * 24 // 24 hours
              },
              cacheableResponse: {
                statuses: [0, 200]
              }
            }
          },
          {
            // The body shell (fingerprinted .glb) and the anatomy bundle
            // (~5.4 MB gz) are only fetched by /body and never change between
            // deploys. CacheFirst means a repeat visit streams them from disk
            // instead of the network. If the anatomy files are ever rebuilt,
            // bump `cacheName` so returning visitors pick up the new bundle.
            urlPattern: /\/models\//i,
            handler: 'CacheFirst',
            options: {
              cacheName: 'body-models-cache',
              expiration: {
                maxEntries: 12,
                maxAgeSeconds: 60 * 60 * 24 * 30 // 30 days
              },
              cacheableResponse: {
                statuses: [0, 200]
              }
            }
          },
          {
            urlPattern: /\.(?:png|jpg|jpeg|svg|gif)$/,
            handler: 'CacheFirst',
            options: {
              cacheName: 'images-cache',
              expiration: {
                maxEntries: 50,
                maxAgeSeconds: 60 * 60 * 24 * 30 // 30 days
              }
            }
          }
        ]
      },
      devOptions: {
        enabled: true
      }
    }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        api: 'modern-compiler', // or "modern"
      },
    },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes('node_modules')) {
            if (id.includes('vuetify')) {
              return 'vendor-vuetify';
            }
            if (id.includes('pdfjs-dist')) {
              return 'vendor-pdfjs';
            }
            if (id.includes('date-fns')) {
              return 'vendor-date-fns';
            }
            if (id.includes('quill')) {
              return 'vendor-quill';
            }
            // Three.js is only reachable from the lazy /body explorer. Left in
            // the shared "vendor" chunk it was preloaded by every page (~650 kB
            // raw), so split it out and let only that route download it.
            if (id.includes('node_modules/three')) {
              return 'vendor-three';
            }
            return 'vendor'; // all other node_modules
          }
        },
      },
    },
    chunkSizeWarningLimit: 1000, // Optional: increase limit if preferred
  },
  ssr: {
    noExternal: ['vuetify'],
  },
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: 'src/setupTests.ts',
  },
});
