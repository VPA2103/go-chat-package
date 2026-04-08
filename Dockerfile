# Bước 1: Build binary (Sử dụng Golang image chính thức)
FROM golang:1.25-alpine AS builder

# Cài đặt các công cụ cần thiết (nếu cần build các thư viện C)
RUN apk add --no-cache git

# Thiết lập thư mục làm việc bên trong container
WORKDIR /app

# Copy các tệp quản lý thư viện trước để tận dụng cache của Docker
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ mã nguồn vào
COPY . .

# Build ứng dụng thành tệp binary tên là "server"
# CGO_ENABLED=0 giúp tệp chạy được trên môi trường Alpine siêu nhẹ
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Bước 2: Tạo image thực thi (Runtime)
FROM alpine:latest

WORKDIR /root/

# Copy tệp binary từ bước builder sang
COPY --from=builder /app/server .
# Copy thêm tệp .env nếu backend của bạn có dùng
COPY .env .

# Mở cổng (ví dụ backend của bạn chạy cổng 8080)
EXPOSE 8080

# Lệnh để chạy backend
CMD ["./server"]