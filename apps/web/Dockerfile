# Public site (Next.js standalone)
FROM node:22-alpine AS deps
WORKDIR /app
COPY package.json package-lock.json ./
# Retries: a slow connection should not fail the whole build.
RUN npm config set fetch-retries 5 && npm config set fetch-retry-maxtimeout 120000 && \
    (npm ci --no-audit --no-fund || npm ci --no-audit --no-fund || npm ci --no-audit --no-fund)

FROM node:22-alpine AS build
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
ENV NEXT_TELEMETRY_DISABLED=1
# Rewrite targets are fixed at build time; the defaults match docker-compose service names.
ARG API_INTERNAL_URL=http://api:8080
ARG IMGPROXY_INTERNAL_URL=http://imgproxy:8080
ARG STORAGE_INTERNAL_URL=http://storage:8333
ENV API_INTERNAL_URL=$API_INTERNAL_URL IMGPROXY_INTERNAL_URL=$IMGPROXY_INTERNAL_URL STORAGE_INTERNAL_URL=$STORAGE_INTERNAL_URL
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0
RUN addgroup -S app && adduser -S app -G app
COPY --from=build /app/public ./public
COPY --from=build --chown=app:app /app/.next/standalone ./
COPY --from=build --chown=app:app /app/.next/static ./.next/static
USER app
EXPOSE 3000
CMD ["node", "server.js"]
