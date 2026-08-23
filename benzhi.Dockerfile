FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# 预编译一次，确保评测容器内的 Go 项目完整可构建
RUN go build ./...

CMD ["bash"]
