# go-bookmark

命令行书签管理器，JSON 文件存储。支持标签筛选、搜索、增删。

## 用法

```
go-bookmark -add https://go.dev -title "Go 官网" -tags "dev,go"
go-bookmark                                   # 列出全部
go-bookmark -tag go                           # 按标签筛选
go-bookmark -search github                    # 搜索 URL/标题
go-bookmark -tags                             # 列出所有标签
go-bookmark -rm 3                             # 按 ID 删除
go-bookmark -json                             # JSON 输出
```

数据存 `bookmarks.json`，可手动编辑。
