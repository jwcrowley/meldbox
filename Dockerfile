FROM docker.io/node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json* ./
RUN npm install
COPY tailwind.config.js ./
COPY web ./web
COPY internal ./internal
RUN npm run vendor && npm run build:css

FROM docker.io/golang:1.22-bookworm AS build
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /src/web/static /src/web/static
ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown
RUN CGO_ENABLED=1 go build -ldflags "-X gitlab.com/homelab/meldbox/internal/version.Version=$VERSION -X gitlab.com/homelab/meldbox/internal/version.Commit=$COMMIT -X gitlab.com/homelab/meldbox/internal/version.Date=$DATE" -o /out/meldbox ./cmd/meldbox

FROM docker.io/debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates sqlite3 wget \
  && rm -rf /var/lib/apt/lists/* \
  && groupadd --system --gid 10001 meldbox \
  && useradd --system --uid 10001 --gid 10001 --home /var/lib/meldbox --shell /usr/sbin/nologin meldbox \
  && mkdir -p /var/lib/meldbox /app/web/static \
  && chown -R meldbox:meldbox /var/lib/meldbox /app
WORKDIR /app
COPY --from=build /out/meldbox /usr/local/bin/meldbox
COPY --from=assets /src/web/static ./web/static
USER meldbox
EXPOSE 8080
VOLUME ["/var/lib/meldbox"]
ENTRYPOINT ["/usr/local/bin/meldbox"]
