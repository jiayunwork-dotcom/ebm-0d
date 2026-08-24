# ebm-0d：零维行星能量平衡核算命令行工具

输入行星的太阳常数、反照率、发射率与热容，输出平衡温度、时间常数 τ 与太阳阶跃后逐年的温度松弛曲线。

## 构建 / 运行 / 测试

```text
go build ./...
go run . eq example/earth-now.json   # 平衡 + 阶跃松弛；example/earth-now.json 为预置算例
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
