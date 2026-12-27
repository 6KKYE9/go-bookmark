# go-bookmark

收藏夹里的链接越堆越多，真想找的时候一个都翻不出来。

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
