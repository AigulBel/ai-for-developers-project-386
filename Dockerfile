# Stage 1: build frontend into backend/dist
FROM node:26-alpine AS frontend
WORKDIR /app/frontend
RUN npm install -g pnpm@12.29.0
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build

# Stage 2: build Go binary with embedded frontend
FROM golang:1.27-alpine AS backend
WORKDIR /app/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/backend/dist ./dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

# Stage 3: runtime image
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata postgresql \
    && adduser -D -u 10001 app \
    && mkdir -p /var/lib/cal-postgres \
    && chown -R app:app /var/lib/cal-postgres
WORKDIR /app
COPY --from=backend /out/app /app/app
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh
ENV PORT=8080
EXPOSE 8080
USER app
ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/app/app"]
