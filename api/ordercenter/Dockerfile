FROM golang:1.24 AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /out/ordercenter-api ./api/ordercenter

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/ordercenter-api /app/ordercenter-api
COPY api/ordercenter/etc/ordercenter-api-docker.yaml /app/etc/ordercenter-api.yaml
USER 0

EXPOSE 8888
EXPOSE 9091

CMD ["/app/ordercenter-api", "-f", "/app/etc/ordercenter-api.yaml"]
