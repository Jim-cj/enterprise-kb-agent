# ---- Build Stage ----
FROM golang:1.25-alpine AS builder

WORKDIR /app

# 预先复制 go.mod 和 go.sum 来利用 Docker 的层缓存
COPY go.mod go.sum ./
RUN go mod download

# 复制所有源代码
COPY . .

# 构建 Go 应用
# -o /app/server 指定输出文件
# -ldflags "-w -s" 减小二进制文件大小
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server -ldflags "-w -s" main.go

# ---- Final Stage ----
FROM alpine:latest

WORKDIR /app

# 从 builder 阶段复制编译好的二进制文件
COPY --from=builder /app/server .

# 暴露应用端口
EXPOSE 8080

# 运行应用
CMD ["/app/server"]
