FROM golang:1.27-bookworm AS gobuild
ENV GOTOOLCHAIN=auto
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
COPY --from=webbuild /src/static /app/static
COPY --from=webbuild /src/locales /app/locales
EXPOSE 3000
ENV APP_ENV=production \
    PORT=3000 \
    BASE_URL=http://localhost:3000 \
    DATABASE_URL=/opt/gatralaya/data/gatraframework/data/app.db \
    USER_DATABASE_DIR=/opt/gatralaya/data/gatraframework/data/users
VOLUME ["/opt/gatralaya/data"]
CMD ["/app/gatra"]
