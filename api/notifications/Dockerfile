FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/notifications ./cmd/notifications

FROM alpine:3.23
RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S -G app app
COPY --from=build /out/notifications /usr/local/bin/notifications
WORKDIR /app
USER app
EXPOSE 8080 8081
ENTRYPOINT ["notifications"]
CMD ["--config", "/app/configs/notifications.docker.yaml"]
