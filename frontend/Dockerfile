# syntax=docker/dockerfile:1

FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginx:1.27-alpine
# BACKEND_URL is the API origin reachable from this container, for example http://api:8080.
# BACKEND_HOST is the Host header the API expects, for example api:8080.
# nginx forwards /api and /healthz to it, so the browser sees one origin and the cookie and CSRF checks still hold.
ENV PORT=8080 \
    BACKEND_URL=http://api:8080 \
    BACKEND_HOST=api:8080
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
# Generates the resolver config, so the upstream host is resolved per request and nginx starts before the API.
COPY docker/10-resolver.sh /docker-entrypoint.d/10-resolver.sh
RUN chmod +x /docker-entrypoint.d/10-resolver.sh
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/" || exit 1
