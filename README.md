# Leaderboard 排行榜服务

一个纯 Go 标准库实现的排行榜后端服务，支持赛季、榜单与参赛条目的管理，提供积分增减与实时排名、榜单 TOP N 与赛季汇总统计能力。

## 运行

```bash
go run ./cmd/server
```

环境变量：

| 变量 | 默认值 | 说明 |
|------|-------|------|
| `PORT` | 8080 | 监听端口 |
| `ADDR` | `:8080` | 完整监听地址（优先于 PORT） |
| `MAX_PAGE_SIZE` | 100 | 单页最大条数 |
| `TOP_N` | 10 | 榜单 TOP 默认条数 |
| `LOG_LEVEL` | info | 日志级别：debug/info/warn/error |

## API 一览

统一响应结构：`{"code":0,"message":"ok","data":...}`；错误时 `code` 非 0 且 `message` 说明原因。

### 赛季 Season

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/seasons` | 创建赛季 |
| GET | `/api/seasons` | 分页列出赛季 |
| GET | `/api/seasons/{id}` | 获取赛季详情 |
| PUT | `/api/seasons/{id}` | 更新赛季 |
| DELETE | `/api/seasons/{id}` | 删除赛季（有榜单引用时拒绝） |
| GET | `/api/seasons/{id}/stats` | 赛季汇总统计 |

创建赛季请求体：

```json
{ "name": "2026 春季赛", "start_at": "2026-01-01T00:00:00Z", "end_at": "2026-03-31T00:00:00Z" }
```

### 榜单 Board

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/boards` | 创建榜单 |
| GET | `/api/boards` | 分页列出榜单（支持 season_id/type/status/keyword 筛选） |
| GET | `/api/boards/{id}` | 获取榜单详情 |
| PUT | `/api/boards/{id}` | 更新榜单 |
| DELETE | `/api/boards/{id}` | 删除榜单（有参赛条目时拒绝） |
| GET | `/api/boards/{id}/top` | 榜单 TOP N（可用 `top` 参数覆盖） |

创建榜单请求体：

```json
{ "season_id": "<赛季ID>", "name": "个人积分榜", "type": "individual", "status": "active" }
```

### 参赛条目 Entry

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/entries` | 创建条目（加入榜单） |
| GET | `/api/entries` | 分页列出条目（支持 board_id/keyword 筛选） |
| GET | `/api/entries/{id}` | 获取条目详情 |
| PUT | `/api/entries/{id}` | 更新条目 |
| DELETE | `/api/entries/{id}` | 删除条目 |
| POST | `/api/entries/{id}/score` | 增减积分（`delta` 正负均可），自动重算名次 |

创建条目请求体：

```json
{ "board_id": "<榜单ID>", "player": "Alice" }
```

增减积分请求体：

```json
{ "delta": 50 }
```

## 业务说明

- 赛季状态由时间区间自动推导（upcoming/active/finished）。
- 条目积分增减后，同一榜单内所有条目的 `rank` 会按积分降序实时重算。
- 榜单 TOP N 与赛季统计均基于实时积分计算。
