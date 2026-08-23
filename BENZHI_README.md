# BENZHI 评测说明 · task166-timingqa

## 项目定位

数字电路时序例外路径审查工作台（REQ-20260822-028）。芯片验证工程师审查时钟域、
跨时钟域路径与 `false_path`/`multicycle` 时序例外，确认例外不意外遮蔽关键数据路径；
审查决定汇成不可变约束包，绑定设计哈希。

## 命令与构建

```bash
# Go 版本与模块
go 1.26.3, module task166-timingqa

# 构建 / 静态检查 / 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...

# 离线自检（单测覆盖主流程）
go run ./cmd/timingqa --smoke-test
```

## --smoke-test 契约

以 0 退出码结束，验证：

1. 创建设计快照并载入连接图（2 时钟域 / 6 节点 / 6 边）。
2. 分两批枚举路径（游标续跑），产出非空路径集合。
3. 提交两条例外规则：窄规则（不碰关键路径）与宽规则（遮蔽关键路径）。
4. 版本化审查：批准窄规则；过期版本号提交返回 `ErrConflict`（后提交不覆盖）。
5. 全量遮蔽分析：宽规则触发的关键路径被标记 `risk_mask`。
6. 签发约束包（绑定设计哈希），已签发不可重复签发。
7. 重复规则文本幂等返回既有草稿。
8. 关闭重开数据库：快照/规则/游标/约束包全部恢复，枚举不重复写入。

## Docker 双架构

```bash
bash build_benzhi_docker.sh timingqa linux/amd64
docker run --rm timingqa:latest /timingqa --smoke-test   # 必须退出码 0

bash build_benzhi_docker.sh timingqa linux/arm64
docker run --rm timingqa:latest /timingqa --smoke-test   # 必须退出码 0
```

镜像内服务入口 `/timingqa`，默认 `CMD ["--smoke-test"]`。

## 主要 API

- `POST /api/snapshots`、`POST /api/snapshots/{id}/load`
- `POST /api/snapshots/{id}/enumerate`、`POST /api/snapshots/{id}/analyze`
- `POST /api/rules`、`POST /api/rules/{id}/review`（版本冲突返回 409）
- `POST /api/bundles`（签发不可变约束包）
- `GET /api/paths/{id}/proof`（单条路径覆盖证据）
- `GET /api/stats`、`GET /api/health`

完整清单见 README.md。

## 组件版本

- Go 1.26.3（GOTOOLCHAIN=local，CGO_ENABLED=0）
- modernc.org/sqlite v1.52.0（纯 Go 驱动，SQLite 3.46.1）
