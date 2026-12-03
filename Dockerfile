FROM golang:1.25-bookworm AS gobuild
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/gatra ./cmd/gatra

FROM oven/bun:1 AS webbuild
WORKDIR /src
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile
COPY . .
RUN bun run build

FROM debian:bookworm-slim
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
COPY --from=gobuild /out/gatra /app/gatra
COPY --from=webbuild /src/internal/static /app/internal/static
COPY --from=webbuild /src/templates /app/templates
COPY --from=webbuild /src/locales /app/locales
EXPOSE 3000
ENV APP_PORT=3000 DB_PATH=/data/gatra.db
VOLUME /data
CMD ["/app/gatra"]
