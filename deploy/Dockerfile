# uniflow-server and uniflow-worker in one image; pick one with the command.
FROM node:22-alpine AS web
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -o /out/ -ldflags "-X main.version=${VERSION}" ./cmd/...

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tmux git
COPY --from=go /out/ /usr/local/bin/
EXPOSE 8080
CMD ["uniflow", "start", "--listen", ":8080"]
