# --- web UI ---------------------------------------------------------------
FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npx ng build

# --- server -----------------------------------------------------------------
FROM golang:1.27-alpine AS server
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
# Same version as the Makefile: VERSION if given, else `git describe` of the
# checkout (the build context includes .git), else "dev". safe.directory: the
# copied files are not owned by the build user.
ARG VERSION
RUN version="${VERSION:-$(git -c safe.directory='*' describe --tags --always --dirty 2>/dev/null || echo dev)}" && \
    echo "building heliocontrol ${version}" && \
    CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${version}" -o /out/heliocontrol ./cmd/heliocontrol

# --- runtime ----------------------------------------------------------------
FROM alpine:3.22
RUN apk add --no-cache tzdata ca-certificates su-exec && adduser -D -u 1000 helio
WORKDIR /data
COPY --from=server /out/heliocontrol /usr/local/bin/heliocontrol
COPY --chmod=755 docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
ENV TZ=Europe/Vienna
EXPOSE 8080
VOLUME /data
# starts as root only to fix /data ownership, then runs as user "helio"
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["heliocontrol", "-config", "/data/heliocontrol.yaml", "-data", "/data"]
