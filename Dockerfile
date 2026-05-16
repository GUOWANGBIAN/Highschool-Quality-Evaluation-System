FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN go env -w GOPROXY=https://goproxy.cn,direct

COPY go.mod ./
RUN go mod tidy && go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main .

FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/main .
COPY --from=builder /app/web ./web
COPY --from=builder /app/config ./config

RUN mkdir -p /data/uploads

EXPOSE 8080

CMD ["./main"]
