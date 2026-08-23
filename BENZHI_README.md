# BENZHI_README — task202-forceenv 评测说明

## 项目一句话

工业机器人力控轨迹安全包络服务：对带时间戳的关节轨迹与力采样做插值，
检查关节限位 / 关节速度 / 末端力阈值与急停窗口 / 工具-禁入体碰撞求交，
输出首个违规时刻与不可变证据报告。纯后端 HTTP + SQLite 持久化。

## 标准命令（本地）

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/forceenv --smoke-test --db /tmp/forceenv-smoke.db
```

## 入口与标志

```
Usage: forceenv [--addr :8080] [--db forceenv.db] [--smoke-test]
```

- `--smoke-test`：不启动长驻服务；执行端到端自检（见下），退出码 0 = 通过。
- HTTP 路由统一前缀 `/api`，见 README 表格。

## 端到端自检（--smoke-test 契约）

1. 创建 2 关节平面臂机器人（限位 ±170°，速度上限 1.5 rad/s，力阈值 60N，急停窗口 0.5s）并激活；
2. 发布含禁入球体的包络 v1；
3. 上传 0–14s 轨迹与力采样 → finalize → interpolate；
4. 验证 → 断言 `violated`，首个违规 `collision` 且 t≈12s；
5. 发布无碰撞包络 v2（v1 自动 superseded）→ 重跑 → 断言 `passed`；
6. 幂等：相同摘要返回既有轨迹；封存后相同摘要派生新版本；
7. 关闭数据库重开 → 断言轨迹状态、生效包络、违规证据完整恢复。

## 数据库

SQLite（modernc.org/sqlite v1.52.0，纯 Go，CGO_ENABLED=0 可离线构建）。
9 张业务表；重启恢复未完成验证；封存轨迹只读。

## Docker 双架构

- 构建：`bash build_benzhi_docker.sh forceenv linux/amd64|linux/arm64`
- 验证：`docker run --rm forceenv:latest`（默认 CMD `--smoke-test`，退出码 0 即通过）
