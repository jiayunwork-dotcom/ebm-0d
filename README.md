# ebm-0d

ebm-0d 是一个零维行星能量平衡核算工具。你把一颗行星压缩成一个均匀混合的单一层：给它太阳常数、反照率、红外发射率和有效热容，它算出这颗行星的平衡温度、线性化时间常数，以及太阳常数发生阶跃后若干年的温度松弛曲线。

它只做能量平衡这一件事：短波吸收 `S(1-A)/4` 与长波发射 `ε·σ·T⁴` 的收支核算，以及带热容的瞬态方程 `C·dT/dt = S(1-A)/4 − ε·σ·T⁴` 的时间积分。这不是天气预报产品，也不是光谱/大气分层工具；它回答的是「给定这些宏观参数，行星应该多热、多快逼近那个温度」。

## 用法

```bash
go build -o ebm-0d .
./ebm-0d serve -addr :8080
./ebm-0d eq example/earth-now.json
```

### HTTP API

`serve` 子命令启动 JSON API：

| 路由 | 方法 | 说明 |
|------|------|------|
| `/health` | GET | 健康检查 |
| `/api/eq` | POST | 单模型平衡与阶跃响应；body 含 `scenario` 对象，可选 `model`（`stefan`/`newton`）、`conductance`、`reference` |
| `/api/compare` | POST | 同一算例下 Stefan 与 Newton 冷却对比；body 含 `scenario`，可选 `conductance`、`reference` |
| `/api/sensitivity` | POST | 平衡态灵敏度与标准扰动；body 同 `/api/eq` |
| `/api/sweep` | POST | 太阳常数扫描；body 含 `scenario`，可选 `start`/`stop`/`step` |

`scenario` 字段与 JSON 算例文件相同（见下）。响应为 JSON，含平衡温度、τ、63% 响应时间与采样曲线。

`eq` 子命令读一个 JSON 算例，打印平衡温度、时间常数 τ 和阶跃后逐年的温度。`earth-now.json` 是地球量级的预置算例：太阳常数 1361 W/m²（阶跃到 1375）、反照率 0.3、发射率 0.61、热容 1.05e8 J/(m²·K)，平衡温度落在 250–290 K 区间。

算例 JSON 的字段用下划线命名，例如：

```json
{
  "name": "my-planet",
  "solar_base": 1361.0,
  "solar_step": 1375.0,
  "albedo": 0.3,
  "emissivity": 0.61,
  "heat_capacity": 1.05e8,
  "years": 20
}
```

- `solar_base`：阶跃前的太阳常数，决定初始平衡态。
- `solar_step`：阶跃后的太阳常数，平衡与松弛曲线都对着它算。缺省等于 base（纯平衡核算）。
- `initial_temperature`：可选，积分起点；缺省取 base 平衡态（行星先平衡，再被扰动）。
- `years`：积分年限，缺省 20。

还有一个相对写法：`"solar_multiplier": 1.01` 表示阶跃到 base 的 1.01 倍，不用手写 step 值。

## 物理约定

- 平衡方程 `S(1−A)/4 = ε·σ·T⁴`，除以 4 是盘面拦截、球面发射的几何因子；漏掉它地球会算到 400 K 量级。
- 时间常数 `τ ≈ C/(4·ε·σ·T³)`，在平衡温度处线性化。
- 校验：太阳常数 ≤ 0、反照率不在 `[0,1)`、发射率不在 `(0,1]`、热容 ≤ 0 都会直接报错并退出非零。发射率取 0 意味着行星永不辐射，无法达到平衡，同样报错。
- 交叉规则：只加大反照率，温度必然下降；只把太阳常数变为 16 倍，温度变为 2 倍（四次方根）；只把热容加倍，到达 63% 新平衡的时间约加倍。

## 对比线性冷却

`compare` 子命令把同一算例分别跑在四次方辐射定律和线性牛顿冷却定律上，直观展示辐射参数化的影响：

```bash
./ebm-0d compare example/earth-now.json
```

四次方定律下太阳常数乘 16 温度乘 2；线性冷却下平衡温度随太阳常数近似线性增长，16 倍交叉规则不成立。

## 构建与测试

```bash
go build ./...
go test ./...
```

纯标准库，无第三方依赖。求解核心在 `internal/` 下的四个包：`ebm`（平衡与时间常数）、`transient`（自适应 RK4 积分与松弛分析）、`report`（算例读取与输出）、`server`（HTTP 路由），`main.go` 只做子命令与 `ListenAndServe` 接线。
