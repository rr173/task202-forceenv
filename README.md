# task202-forceenv — 工业机器人力控轨迹安全包络服务

纯后端 HTTP 服务：登记机器人几何与动力学配置，定义禁入体安全包络，接收带时间戳的
关节轨迹与力传感器采样，插值后执行**动力学阈值 / 急停窗口 / 碰撞包络求交**检查，
输出首个违规时刻与不可变证据报告。

## 标准命令

```bash
export GO_BIN=/opt/homebrew/bin/go
export GOVERSION=1.26.3

CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" test  ./...
"$GO_BIN" run ./cmd/forceenv --smoke-test --db smoke.db
```

## 启动服务

```bash
"$GO_BIN" run ./cmd/forceenv --addr :8080 --db forceenv.db
```

## 核心闭环

1. 登记机器人（关节限位、速度上限、力阈值、急停窗口、连杆与工具几何）→ 激活
2. 定义安全包络（球 / 圆柱 / 长方体 / 平面禁入体）→ 发布
3. 上传轨迹（关节角+时间戳）与力采样（N）→ finalize → interpolate
4. 触发验证 → 违规（首个违规时刻+证据）或通过
5. 替换包络重跑 → 通过后发布新安全包；封存轨迹

## 主要 API（前缀 /api）

| 能力 | 入口 |
|------|------|
| 机器人 CRUD/激活/停用 | `POST/GET /api/robots`、`GET/PUT /api/robots/{id}`、`POST /api/robots/{id}/activate\|retire`、`GET /api/robots/{id}/limits` |
| 包络与禁入体 | `POST/GET /api/envelopes`、`GET /api/envelopes/{id}`、`POST /api/envelopes/{id}/bodies`、`DELETE /api/envelopes/{id}/bodies/{bodyId}`、`POST /api/envelopes/{id}/publish`、`GET /api/envelopes/active` |
| 轨迹接收 | `POST/GET /api/trajectories`、`GET /api/trajectories/{id}`、`POST /api/trajectories/{id}/points\|samples\|finalize\|interpolate\|archive` |
| 验证与证据 | `POST /api/trajectories/{id}/validate`、`GET /api/validations/{runId}`、`GET /api/validations/{runId}/violations`、`GET /api/trajectories/{id}/first-violation` |
| 健康与自检 | `GET /api/health`、`GET /api/selfcheck` |

## 持久化

SQLite（纯 Go 驱动 `modernc.org/sqlite`，CGO 无关）：robots / envelopes / envelope_bodies /
trajectories / trajectory_points / force_samples / trajectory_segments / validation_runs / violations。
重启后恢复未完成验证，相同轨迹摘要幂等，封存轨迹只允许新验证版本。

## 并发与错误边界

- 同一轨迹同一时刻只允许一个 running 验证任务（服务层互斥 + 库内查询双重防护）。
- 拒绝：关节维度不匹配、同刻冲突帧、力单位非 N、发布包络直接修改。
- 采样缺口超过阈值 → 结论 `inconclusive`（不可判定），不强行出结论。

## Docker 双架构

```bash
bash build_benzhi_docker.sh forceenv linux/amd64
bash build_benzhi_docker.sh forceenv linux/arm64
docker run --rm forceenv:latest            # 默认 --smoke-test，退出码 0 表示通过
```
