# 第一阶段：编译 API，准备数据库迁移工具
FROM golang:1.26.5-bookworm AS build

WORKDIR /src

COPY services/api/go.mod services/api/go.sum ./
RUN go mod download

COPY services/api/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/server ./cmd/server

RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@v3.27.2

# 第二阶段：运行 API
FROM debian:bookworm-slim

RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates tzdata \
  && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build /go/bin/goose /usr/local/bin/goose
COPY services/api/migrations /app/migrations

USER 65534:65534

EXPOSE 8080

CMD ["/app/server"]