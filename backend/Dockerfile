# syntax=docker/dockerfile:1
# The build stage runs natively and cross-compiles, so multi-arch builds are fast.
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Declared here, not at the top: a new VERSION must not invalidate the module download.
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/guest-manager ./cmd/server
# Media dir owned by the runtime user so a fresh named volume mounted here is writable.
RUN mkdir -p /out/media

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/guest-manager /guest-manager
COPY --from=build --chown=nonroot:nonroot /out/media /media
ENV HTTP_ADDR=:8080 MEDIA_DIR=/media TZ=Asia/Kolkata
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/guest-manager"]
