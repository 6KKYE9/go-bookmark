package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"go-bookmark/internal/bk"
)

var storePath = "bookmarks.json"

func run() error {
	addURL := flag.String("add", "", "添加书签 URL")
	title := flag.String("title", "", "标题（配合 -add）")
	tags := flag.String("tags", "", "标签，逗号分隔（配合 -add）")
	tag := flag.String("tag", "", "按标签筛选")
	search := flag.String("search", "", "搜索 URL 或标题")
	deleteID := flag.Int64("rm", 0, "按 ID 删除")
	listTags := flag.Bool("tags", false, "列出所有标签")
	jsonOut := flag.Bool("json", false, "JSON 输出")
	flag.Parse()

	s, err := bk.Load(storePath)
	if err != nil {
		return err
	}

	switch {
	case *addURL != "":
		tagList := []string{}
		if *tags != "" {
			for _, t := range strings.Split(*tags, ",") {
				tagList = append(tagList, strings.TrimSpace(t))
			}
		}
		b, err := s.Add(*addURL, *title, tagList)
		if err != nil {
			return err
		}
		if err := s.Save(); err != nil {
			return err
		}
		fmt.Printf("已添加 #%d: %s\n", b.ID, b.URL)
	case *deleteID > 0:
		if s.Delete(*deleteID) {
			s.Save()
			fmt.Printf("已删除 #%d\n", *deleteID)
		} else {
			fmt.Printf("没找到 #%d\n", *deleteID)
		}
	case *listTags:
		for _, t := range bk.SortedTags(s.Tags()) {
			fmt.Println(t)
		}
	case *search != "":
		printResults(s.Search(*search), *jsonOut)
	case *tag != "":
		printResults(s.List(*tag), *jsonOut)
	default:
		printResults(s.List(""), *jsonOut)
	}
	return nil
}

func printResults(list []bk.Bookmark, jsonOut bool) {
	if jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(list)
		return
	}
	for _, b := range list {
		fmt.Printf("#%d [%s] %s\n", b.ID, b.Added.Format("2006-01-02"), b.Title)
		fmt.Printf("    %s\n", b.URL)
		if len(b.Tags) > 0 {
			fmt.Printf("    标签: %s\n", strings.Join(b.Tags, ", "))
		}
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
