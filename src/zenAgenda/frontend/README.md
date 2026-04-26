# Zen Agenda Frontend

Vue 3 + TypeScript frontend for the Zen Agenda PDF generator.

## Development

```bash
# Install dependencies
bun install

# Start dev server (default port 5173)
bun run dev

# Start on specific port
bun run dev --port 5173 --host 0.0.0.0

# Build for production
bun run build

# Preview production build
bun run preview
```

## Features

- Generate personalized agenda PDFs based on birth date
- Simple form interface with birth date, year, and language inputs
- Direct download of generated PDF files
- Automatic proxy to backend API (localhost:9091)

## Configuration

The frontend proxies API requests to the backend server running on `http://localhost:9091`.

To change the backend URL, edit `vite.config.ts`:

```typescript
server: {
  proxy: {
    '/api': {
      target: 'http://localhost:9091', // Change this
      changeOrigin: true,
    }
  }
}
```

## Port Conflict

If you encounter 404 errors, ensure no other application is using the port (default 5173). Use a different port with `--port` flag if needed.
