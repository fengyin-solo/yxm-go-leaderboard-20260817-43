# Bug 是什么

榜单条目链路在积分变更、排名重算、Top 列表、赛季统计和零分条目可见性上不一致。加分后分数被反向处理，排名按低分优先，零分条目不会出现在条目列表中，赛季统计无法得到正确最高分。

# 如何触发

在项目根目录运行：

```bash
go test ./... -count=20
```

# 错误信息

稳定出现 `TestAddScoreAndRanking`、`TestTopEntries`、`TestSeasonStats`、`TestDeleteBoardWithEntries` 和 `TestEntryCRUD` 失败，例如 `Bob 应为第 1 名(100 分)，实际 score=-100 rank=0`、`应返回 2 条，实际 0`、`条目数应为 2，实际 0`。
