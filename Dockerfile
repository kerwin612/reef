# Stage 1: Build Console
FROM node:22-slim AS console-builder
RUN corepack enable pnpm
WORKDIR /build/console
COPY console/package.json console/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY console/ .
RUN pnpm run build

# Stage 2: Build Probe
FROM node:22-slim AS probe-builder
RUN corepack enable pnpm
WORKDIR /build/probe
COPY probe/package.json probe/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY probe/ .
RUN pnpm run build

# Stage 3: Build Go binary
FROM golang:1.22-bookworm AS go-builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=console-builder /build/console/dist ./console/dist
COPY --from=probe-builder /build/probe/dist ./probe/dist
RUN CGO_ENABLED=0 go build -o /reef ./cmd/reef

# Stage 4: Runtime
FROM gcr.io/distroless/static-debian12
COPY --from=go-builder /reef /reef
EXPOSE 9520
ENTRYPOINT ["/reef"]
