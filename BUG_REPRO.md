# Bug 是什么

多个写入校验点的契约不一致。非法赛季时间范围没有被拦截，默认榜单类型在部分请求路径中没有填充，零积分变动未被拒绝，同时扣分请求被错误当成非法输入。

# 如何触发

在项目根目录运行：

```bash
go test ./... -count=20
```

# 错误信息

稳定出现 `TestCreateSeasonValidatesTimeRange`、`TestAddScoreAndRanking`、`TestAddScoreRejectsZero` 和 `TestDeleteSeasonWithBoards` 失败，例如 `结束时间早于开始时间应返回错误`、`Bob 扣分失败: delta: 积分变动不能为 0`、`积分变动为 0 应返回错误`。
