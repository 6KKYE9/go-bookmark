package bk

import (
	"os"
	"testing"
)

func TestAddAndList(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.Add("https://go.dev", "Go 官网", []string{"dev", "go"})
	s.Add("https://gitee.com", "Gitee", []string{"dev", "git"})

	if len(s.List("")) != 2 {
		t.Fatal("应有 2 条")
	}
}

func TestTagFilter(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.Add("https://a.com", "A", []string{"news"})
	s.Add("https://b.com", "B", []string{"dev"})

	got := s.List("dev")
	if len(got) != 1 {
		t.Fatalf("dev 标签应有 1 条，实际 %d", len(got))
	}
}

func TestSearch(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.Add("https://github.com", "GitHub", nil)

	got := s.Search("github")
	if len(got) != 1 {
		t.Fatal("搜 github 应找到 1 条")
	}
}

func TestDelete(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := s.Add("https://x.com", "X", nil)
	if !s.Delete(b.ID) {
		t.Fatal("删除应成功")
	}
	if s.Delete(b.ID) {
		t.Fatal("重复删除应返回 false")
	}
	if len(s.List("")) != 0 {
		t.Fatal("删除后列表应为空")
	}
}

func TestTags(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.Add("https://a.com", "A", []string{"go", "web"})
	s.Add("https://b.com", "B", []string{"go", "tools"})

	tags := s.Tags()
	if len(tags) != 3 {
		t.Fatalf("应有 3 个标签，实际 %d", len(tags))
	}
}

func TestSaveAndReload(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	s.Add("https://example.com", "Example", []string{"test"})
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}

	s2, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.List("")) != 1 {
		t.Fatal("重新加载后应有 1 条")
	}
}

func TestEmptyURL(t *testing.T) {
	p := testPath(t)
	s, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Add("", "xxx", nil); err == nil {
		t.Fatal("空 URL 应报错")
	}
}

func testPath(t *testing.T) string {
	t.Helper()
	return t.TempDir() + "/bookmarks.json"
}

func BenchmarkList(b *testing.B) {
	_ = os.Remove("bench_test.json")
	s, _ := Load("bench_test.json")
	for i := 0; i < 100; i++ {
		s.Add("https://example.com/page", "Page", []string{"bench"})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.List("bench")
	}
	os.Remove("bench_test.json")
}
