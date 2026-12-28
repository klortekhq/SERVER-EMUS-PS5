FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server-emus-ps5 ./cmd/server

FROM scratch
COPY --from=builder /out/server-emus-ps5 /server-emus-ps5
USER 65534:65534
EXPOSE 8787/tcp 8787/udp
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/server-emus-ps5", "-healthcheck", "http://127.0.0.1:8787/api/v1/health"]
ENTRYPOINT ["/server-emus-ps5"]
