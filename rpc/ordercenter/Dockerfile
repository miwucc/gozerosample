FROM golang:1.24 AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /out/ordercenter-rpc ./rpc/ordercenter

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/ordercenter-rpc /app/ordercenter-rpc
COPY rpc/ordercenter/etc/ordercenter-rpc-docker.yaml /app/etc/ordercenter-rpc.yaml
USER 0

EXPOSE 8080
EXPOSE 6470

CMD ["/app/ordercenter-rpc", "-f", "/app/etc/ordercenter-rpc.yaml"]
