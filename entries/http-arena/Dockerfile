FROM ghcr.io/xgo-dev/llgo:v0.12.0 AS builder

WORKDIR /app
COPY main.go ./
RUN go mod init llgo-stdlib && llgo build -O2 -o /app/server .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/server /app/server

ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/server"]
