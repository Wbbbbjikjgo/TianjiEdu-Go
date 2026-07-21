# 天机学堂 Go 版本 Dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 编译所有服务
ARG SERVICE=gateway
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/${SERVICE} ./app/${SERVICE}

# 运行阶段
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
ARG SERVICE=gateway
COPY --from=builder /build/${SERVICE} ./server
COPY app/${SERVICE}/etc ./etc

EXPOSE 8080
ENTRYPOINT ["./server"]
