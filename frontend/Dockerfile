# syntax=docker/dockerfile:1

# ---- Stage 1: build the static assets ---------------------------------------
FROM node:22-alpine AS build

WORKDIR /app

# Install dependencies against the lockfile first so this layer is cached until
# the lockfile actually changes.
COPY package.json package-lock.json ./
RUN npm ci

# Build the production bundle (runs `tsc -b && vite build`).
COPY . .
RUN npm run build

# ---- Stage 2: serve with nginx ----------------------------------------------
FROM nginx:1.27-alpine AS runtime

# SPA fallback + /api reverse proxy to the backend service.
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1/ >/dev/null 2>&1 || exit 1

CMD ["nginx", "-g", "daemon off;"]
