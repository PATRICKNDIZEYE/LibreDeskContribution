# Frontend Setup & Development Guide

## Overview

LibreDesk has a Vue.js frontend that can be:
1. **Built for production** - Embedded into the Go binary (served from `frontend/dist`)
2. **Run in development mode** - Separate Vite dev server on port 8000 (proxies to backend on 9000)

## Quick Start

### Option 1: Production Build (Recommended)

Build the frontend and embed it into the Go backend:

```bash
# Install dependencies and build frontend
make install-deps
make frontend-build

# Then run the backend (it will serve the built frontend)
go run ./cmd --config config.toml
```

The frontend will be served from `http://localhost:9000` along with the backend.

### Option 2: Development Mode (Hot Reload)

Run frontend and backend separately for faster development:

**Terminal 1 - Backend:**
```bash
go run ./cmd --config config.toml
```

**Terminal 2 - Frontend Dev Server:**
```bash
cd frontend
pnpm install  # First time only
pnpm dev
```

- Frontend dev server: `http://localhost:8000`
- Backend API: `http://localhost:9000`
- Vite proxies `/api`, `/logout`, `/uploads`, `/ws` to the backend

## Prerequisites

### Install pnpm (Recommended)

```bash
# macOS
brew install pnpm

# Or using npm
npm install -g pnpm

# Or using curl
curl -fsSL https://get.pnpm.io/install.sh | sh -
```

### Or use npm/yarn

If you don't have pnpm, you can use npm (but pnpm is faster):

```bash
cd frontend
npm install
npm run dev  # or npm run build
```

## Available Commands

### Using Makefile

```bash
# Install all dependencies (frontend + backend tools)
make install-deps

# Build frontend for production
make frontend-build

# Run backend (serves built frontend from frontend/dist)
make run-backend

# Run frontend dev server only
make run-frontend

# Build everything (frontend + backend + embed)
make build
```

### Using pnpm/npm directly

```bash
cd frontend

# Install dependencies
pnpm install  # or npm install

# Development mode (hot reload)
pnpm dev      # or npm run dev

# Build for production
pnpm build    # or npm run build

# Preview production build
pnpm preview  # or npm run preview
```

## How It Works

### Production Build

1. Frontend is built with `pnpm build` → creates `frontend/dist/`
2. The Go backend embeds `frontend/dist/` using `stuffbin`
3. Backend serves frontend files at `/` and static assets at `/assets/`, `/images/`
4. All routes (except API) serve `index.html` for Vue Router

### Development Mode

1. Vite dev server runs on port 8000
2. Vite proxies API requests to backend on port 9000
3. Hot Module Replacement (HMR) enables instant updates
4. Backend still handles authentication, sessions, etc.

## File Structure

```
frontend/
├── dist/              # Production build output (generated)
├── public/            # Static assets
├── src/               # Source code
│   ├── components/    # Vue components
│   ├── views/         # Page views
│   ├── stores/        # Pinia stores
│   ├── router/        # Vue Router
│   └── ...
├── package.json       # Dependencies
├── vite.config.js     # Vite configuration
└── tailwind.config.js # Tailwind CSS config
```

## Common Issues

### "pnpm: command not found"

Install pnpm (see Prerequisites above) or use npm instead.

### Frontend shows "Cannot GET /"

**Production build:**
- Make sure you ran `make frontend-build` or `pnpm build`
- Check that `frontend/dist/index.html` exists
- Rebuild the backend: `make build` or run with `go run ./cmd`

**Development mode:**
- Make sure Vite dev server is running: `cd frontend && pnpm dev`
- Access frontend at `http://localhost:8000` (not 9000)

### API calls failing in dev mode

- Make sure backend is running on port 9000
- Check Vite proxy config in `vite.config.js`
- Check browser console for CORS/connection errors

### Changes not reflecting

**Production:**
- Rebuild frontend: `make frontend-build`
- Restart backend

**Development:**
- Vite should auto-reload (check terminal for errors)
- Hard refresh browser: Cmd+Shift+R (Mac) or Ctrl+Shift+R (Windows)

## Tech Stack

- **Vue 3** - Frontend framework
- **Vite** - Build tool & dev server
- **Vue Router** - Routing
- **Pinia** - State management
- **Tailwind CSS** - Styling
- **Radix Vue** - UI components
- **Axios** - HTTP client
- **Vee-Validate** - Form validation

## Next Steps

1. ✅ Build frontend: `make frontend-build`
2. ✅ Run backend: `go run ./cmd --config config.toml`
3. ✅ Open `http://localhost:9000`
4. ✅ Login and explore the UI

For active development, use the dev mode setup (Option 2) for faster iteration.

