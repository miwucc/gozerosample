FROM golang:1.24 AS builder

WORKDIR /src

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o /out/usercenter-api ./api/usercenter

FROM gcr.io/distroless/base-debian12

WORKDIR /app

COPY --from=builder /out/usercenter-api /app/usercenter-api
COPY api/usercenter/etc/usercenter-api-docker.yaml /app/etc/usercenter-api.yaml
USER 0

EXPOSE 8889
EXPOSE 9092

CMD ["/app/usercenter-api", "-f", "/app/etc/usercenter-api.yaml"]
