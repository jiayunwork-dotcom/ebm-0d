# ebm-0d — Go 零维行星能量平衡 HTTP/CLI 服务（Stefan-Boltzmann + RK4 瞬态）

给定太阳常数、反照率、红外发射率与有效热容，计算行星平衡温度、线性化时间常数 τ 与太阳常数阶跃后的温度松弛曲线；支持 Stefan-Boltzmann 四次方辐射与 Newton 线性冷却对比。提供 CLI（eq/compare）与 HTTP API（/health、/api/eq、/api/compare、/api/sensitivity、/api/sweep）。

## 构建 / 运行 / 测试

```text
go build ./...
go run . serve -addr :8080
go run . eq example/earth-now.json
go test ./...
```

HTTP 路由：`GET /health`；`POST /api/eq`、`POST /api/compare`（JSON body，字段见项目 README）。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name ebm-0d-b14 <image-name>:latest
curl -sS http://127.0.0.1:$PORT/health
```
