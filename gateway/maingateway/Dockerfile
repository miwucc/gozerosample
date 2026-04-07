FROM golang:1.24 AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /out/main-gateway ./gateway/maingateway

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/main-gateway /app/main-gateway
COPY gateway/maingateway/etc/main-gateway.docker.yaml /app/etc/main-gateway.yaml
COPY gateway/maingateway/protosets /app/protosets
USER 0

EXPOSE 8890
EXPOSE 9095

CMD ["/app/main-gateway", "-f", "/app/etc/main-gateway.yaml"]
