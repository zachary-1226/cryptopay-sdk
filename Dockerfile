# 使用官方 Go 1.21 轻量级 alpine 镜像
FROM golang:1.21-alpine

# 全局设定工作目录为 /app
WORKDIR /app

# 安装必要的系统级依赖
# git: 满足 Go 模块及用户对 Git 历史的要求
# gcc, musl-dev: 满足部分底层库对 C 编译器的需求
RUN apk add --no-cache git gcc musl-dev

# 拷贝依赖管理文件，利用镜像缓存
COPY go.mod go.sum ./

# 下载 Go 依赖并清理/验证缓存
RUN go mod download && go mod verify

# 拷贝当前目录下所有文件到容器（包含 .git 文件夹）
COPY . .

# 暴露常用的服务端口（如果后续添加 Web 服务逻辑）
EXPOSE 8080

# 启动命令：
# 作为一个 SDK/库项目，默认执行所有测试以验证环境存活。
# 如果项目中有主服务入口，可修改为类似: CMD ["go", "run", "main.go", "-b", "0.0.0.0"]
CMD ["go", "test", "-v", "./..."]
