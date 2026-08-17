# Bug 是什么

赛季与榜单的关联校验链路失效。不存在的赛季可以创建榜单，按赛季筛选榜单返回错误结果，活跃榜单没有出现在列表中，导致有榜单的赛季仍可能被删除。

# 如何触发

在项目根目录运行：

```bash
go test ./... -count=20
```

# 错误信息

稳定出现 `TestCreateBoardRequiresExistingSeason`、`TestSeasonStats`、`TestDeleteSeasonWithBoards`、`TestListBoardsFilter` 和 `TestBoardCRUD` 失败，例如 `关联不存在的赛季应返回错误`、`榜单数应为 1，实际 0`、`按赛季筛选结果错误: total=0 len=0`。
