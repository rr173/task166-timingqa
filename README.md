# task166-timingqa · 数字电路时序例外路径审查工作台

基于 REQ-20260822-028 生成。芯片验证工程师载入设计快照的时钟域与寄存器连接关系，
提交 `false_path` / `multicycle` 等时序例外规则，系统沿时钟边界枚举受影响路径，
为每条路径给出被覆盖或遗漏的证明；审查者针对高风险遮蔽路径确认、驳回或要求缩小规则，
通过的决定汇成不可变约束包，绑定设计哈希可回溯。

## 业务闭环

1. 创建设计快照 → 载入连接图（时钟/节点/边）→ 置为可审查。
2. 提交例外规则 → 校验端点引用、空覆盖、跨快照与重复文本。
3. 枚举寄存器到寄存器的时序路径（游标驱动，支持重启续跑）。
4. 规则匹配生成覆盖证明，识别**风险遮蔽**（宽泛规则同时遮蔽关键路径）。
5. 版本化审查：同规则并发审查以版本号比较，后提交不得覆盖前一决定。
6. 已接受规则汇成约束包签发，绑定设计哈希；已签发包不可修改。

## 标准命令

```bash
# 离线自检（建库 + 全流程 + 重启恢复验证）
go run ./cmd/timingqa --smoke-test

# 启动服务
go run ./cmd/timingqa -addr :8080 -db timingqa.db
```

## API 一览（前缀 /api）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | /api/snapshots | 创建设计快照 |
| GET | /api/snapshots | 快照列表 |
| GET | /api/snapshots/{id} | 快照详情 |
| POST | /api/snapshots/{id}/load | 载入设计文本 |
| POST | /api/snapshots/{id}/reviewable | 置为可审查 |
| POST | /api/snapshots/{id}/freeze | 冻结快照 |
| POST | /api/snapshots/{id}/expire | 过期快照 |
| GET | /api/snapshots/{id}/clocks | 时钟域列表 |
| POST | /api/snapshots/{id}/clocks | 添加时钟域 |
| GET | /api/snapshots/{id}/nodes | 节点列表 |
| POST | /api/snapshots/{id}/nodes | 添加节点 |
| POST | /api/snapshots/{id}/edges | 添加边 |
| GET | /api/snapshots/{id}/graph | 快照拓扑聚合 |
| POST | /api/snapshots/{id}/enumerate | 触发路径枚举（游标续跑） |
| POST | /api/snapshots/{id}/analyze | 全量路径遮蔽分析 |
| GET | /api/snapshots/{id}/paths | 路径列表（状态/数量过滤） |
| GET | /api/paths/{id} | 单条路径 |
| GET | /api/paths/{id}/proof | 路径覆盖证明 |
| POST | /api/rules | 提交例外规则 |
| GET | /api/snapshots/{id}/rules | 规则列表 |
| GET | /api/rules/{id} | 规则详情 |
| POST | /api/rules/{id}/pending | 草稿置为待审 |
| POST | /api/rules/{id}/review | 提交审查决定（带版本号） |
| GET | /api/rules/{id}/reviews | 审查历史 |
| POST | /api/rules/{id}/revoke | 撤销规则 |
| POST | /api/bundles | 签发约束包 |
| GET | /api/bundles | 约束包列表 |
| GET | /api/bundles/{id} | 约束包详情 |
| POST | /api/bundles/{id}/replace | 替代约束包 |
| GET | /api/stats | 全局统计 |
| GET | /api/health | 健康检查 |

## 设计文本语法

```
clock <name> <freqMHz> [phase] [derived:<parent>]
port  <name> [critical]
reg   <name> <clock> [critical]
comb  <name> [critical]
edge  <from> <to> <delayPS>
```

## 持久化

SQLite 保存设计快照、时钟域、节点边、路径、规则、审查决定、枚举游标与约束包。
服务重启后从未完成的枚举游标继续；签发包固定关联设计哈希与规则集合，不受后续编辑影响。

## 目录结构

```
cmd/timingqa/          入口（--addr/--db/--smoke-test）
internal/model/        实体与领域错误
internal/parser/       连接图文本解析
internal/timing/       时序图、路径枚举、规则匹配、时钟依赖
internal/proof/        覆盖证明与风险遮蔽识别
internal/review/       版本化审查
internal/bundle/       约束包签发
internal/store/        SQLite 持久化
internal/service/      业务编排
internal/httpapi/      REST API
internal/smoke/        离线自检
```
