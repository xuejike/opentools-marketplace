package history

import (
	"fmt"
	"strings"
	"testing"
)

func TestAddIgnoresBlankAndImmediateDuplicate(t *testing.T) {
	var h History
	if h.Add(FromText("  \n", 1), 1) {
		t.Error("空白文本不应记录")
	}
	if !h.Add(FromText("a", 1), 1) || h.Add(FromText("a", 2), 2) {
		t.Error("相邻重复应被忽略")
	}
	if len(h.Items) != 1 {
		t.Fatalf("len = %d", len(h.Items))
	}
}

func TestAddMovesExistingToFrontKeepingPin(t *testing.T) {
	var h History
	h.Add(FromText("a", 1), 1)
	h.Add(FromText("b", 2), 2)
	h.TogglePin(h.Items[1].ID) // 固定 a
	h.Add(FromText("c", 3), 3)
	h.Add(FromText("a", 4), 4)
	if h.Items[0].Text != "a" || !h.Items[0].Pinned {
		t.Errorf("a 应在最前且保持固定: %+v", h.Items)
	}
	if len(h.Items) != 3 {
		t.Errorf("不应产生重复: %+v", h.Items)
	}
}

func TestCapacityNeverEvictsPinned(t *testing.T) {
	var h History
	h.Add(FromText("keep", 0), 0)
	h.TogglePin(h.Items[0].ID)
	for i := 0; i < MaxItems+20; i++ {
		h.Add(FromText(fmt.Sprintf("item-%d", i), int64(i)), int64(i))
	}
	if len(h.Items) != MaxItems {
		t.Errorf("len = %d, 期望 %d", len(h.Items), MaxItems)
	}
	if _, ok := findText(h, "keep"); !ok {
		t.Error("固定项不应被淘汰")
	}
}

func findText(h History, text string) (Item, bool) {
	for _, it := range h.Items {
		if it.Text == text {
			return it, true
		}
	}
	return Item{}, false
}

func TestClearKeepsPinned(t *testing.T) {
	var h History
	h.Add(FromText("a", 1), 1)
	h.Add(FromText("b", 2), 2)
	h.TogglePin(h.Items[0].ID)
	h.Clear()
	if len(h.Items) != 1 || !h.Items[0].Pinned {
		t.Errorf("清空后应只剩固定项: %+v", h.Items)
	}
}

func TestFilterIsCaseInsensitive(t *testing.T) {
	var h History
	h.Add(FromText("Hello World", 1), 1)
	h.Add(FromText("other", 2), 2)
	if got := h.Filter("WORLD"); len(got) != 1 || got[0].Text != "Hello World" {
		t.Errorf("Filter = %+v", got)
	}
	if got := h.Filter(""); len(got) != 2 {
		t.Errorf("空查询应返回全部: %+v", got)
	}
}

func TestPreviewTruncatesByRuneNotByte(t *testing.T) {
	long := strings.Repeat("中", 80)
	p := Preview(long)
	if r := []rune(p); len(r) != PreviewRunes+1 || r[len(r)-1] != '…' {
		t.Errorf("预览应按字符截断: %q", p)
	}
	if got := Preview("a\n  b\t c"); got != "a b c" {
		t.Errorf("应折叠空白: %q", got)
	}
}

func TestAgo(t *testing.T) {
	cases := map[int64]string{10: "刚刚", 120: "2 分钟前", 7200: "2 小时前", 172800: "2 天前"}
	for d, want := range cases {
		if got := Ago(0, d); got != want {
			t.Errorf("Ago(%d) = %q, 期望 %q", d, got, want)
		}
	}
}

// 多格式测试

func TestFromFormats_TextOnly(t *testing.T) {
	formats := []Format{{Name: FormatText, Data: []byte("hello world")}}
	item := FromFormats(formats, nil, 100)
	if item.Kind != KindText {
		t.Errorf("kind = %s, want text", item.Kind)
	}
	if item.Text != "hello world" {
		t.Errorf("text = %q, want 'hello world'", item.Text)
	}
	if item.Preview != "hello world" {
		t.Errorf("preview = %q, want 'hello world'", item.Preview)
	}
	if item.Hash == "" {
		t.Error("hash 不应为空")
	}
}

func TestFromFormats_HTML(t *testing.T) {
	formats := []Format{
		{Name: FormatHTML, Data: []byte("<b>bold</b>")},
		{Name: FormatText, Data: []byte("bold")},
	}
	item := FromFormats(formats, nil, 100)
	if item.Kind != KindHTML {
		t.Errorf("kind = %s, want html", item.Kind)
	}
	if item.Text != "bold" {
		t.Errorf("text = %q, want 'bold'", item.Text)
	}
}

func TestFromFormats_Image(t *testing.T) {
	// 最小有效 PNG（1x1 像素）
	pngData := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, // PNG 签名
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52, // IHDR chunk
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, // 1x1
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x00, 0x02, 0x00, 0x01, 0xe2, 0x21, 0xbc,
		0x33, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}
	formats := []Format{{Name: FormatPNG, Data: pngData}}
	item := FromFormats(formats, nil, 100)
	if item.Kind != KindImage {
		t.Errorf("kind = %s, want image", item.Kind)
	}
	if !strings.Contains(item.Preview, "图片") {
		t.Errorf("preview = %q, 应包含 '图片'", item.Preview)
	}
}

func TestFromFormats_Files(t *testing.T) {
	files := []string{"C:\\Users\\test\\document.pdf", "C:\\Users\\test\\image.png"}
	formats := []Format{{Name: FormatText, Data: []byte("")}}
	item := FromFormats(formats, files, 100)
	if item.Kind != KindFiles {
		t.Errorf("kind = %s, want files", item.Kind)
	}
	if !strings.Contains(item.Preview, "2 个文件") {
		t.Errorf("preview = %q, 应包含 '2 个文件'", item.Preview)
	}
	if len(item.Files) != 2 {
		t.Errorf("files 长度 = %d, want 2", len(item.Files))
	}
}

func TestFromFormats_Dedup(t *testing.T) {
	formats := []Format{{Name: FormatText, Data: []byte("hello")}}
	item1 := FromFormats(formats, nil, 100)
	item2 := FromFormats(formats, nil, 200)
	if item1.Hash != item2.Hash {
		t.Error("相同内容应有相同哈希")
	}
}

func TestAdd_MultiFormat(t *testing.T) {
	var h History
	formats := []Format{
		{Name: FormatHTML, Data: []byte("<b>bold</b>")},
		{Name: FormatText, Data: []byte("bold")},
	}
	item := FromFormats(formats, nil, 100)
	if !h.Add(item, 100) {
		t.Error("首次添加应成功")
	}
	if len(h.Items) != 1 {
		t.Fatalf("len = %d, want 1", len(h.Items))
	}
	if h.Items[0].Kind != KindHTML {
		t.Errorf("kind = %s, want html", h.Items[0].Kind)
	}
	// 重复添加应忽略
	if h.Add(item, 200) {
		t.Error("重复内容应被忽略")
	}
}

func TestFilter_SearchFiles(t *testing.T) {
	var h History
	files := []string{"C:\\Users\\test\\document.pdf"}
	formats := []Format{{Name: FormatText, Data: []byte("")}}
	item := FromFormats(formats, files, 100)
	h.Add(item, 100)

	if got := h.Filter("document"); len(got) != 1 {
		t.Errorf("按文件名搜索应匹配: %+v", got)
	}
	if got := h.Filter("pdf"); len(got) != 1 {
		t.Errorf("按扩展名搜索应匹配: %+v", got)
	}
}

func TestKindIcon(t *testing.T) {
	if KindIcon(KindText) != "📝" {
		t.Errorf("text icon = %q", KindIcon(KindText))
	}
	if KindIcon(KindImage) != "🖼️" {
		t.Errorf("image icon = %q", KindIcon(KindImage))
	}
	if KindIcon(KindFiles) != "📁" {
		t.Errorf("files icon = %q", KindIcon(KindFiles))
	}
}

func TestFromText_BackwardCompat(t *testing.T) {
	item := FromText("hello", 100)
	if item.Kind != KindText {
		t.Errorf("kind = %s, want text", item.Kind)
	}
	if item.Text != "hello" {
		t.Errorf("text = %q, want 'hello'", item.Text)
	}
	if len(item.Formats) != 1 {
		t.Errorf("formats 长度 = %d, want 1", len(item.Formats))
	}
}

func TestAdd_BackwardCompat(t *testing.T) {
	var h History
	// 旧式调用：直接传 Text 字段
	item := Item{Text: "hello"}
	if !h.Add(item, 100) {
		t.Error("旧式调用应成功")
	}
	if h.Items[0].Kind != KindText {
		t.Errorf("kind = %s, want text", h.Items[0].Kind)
	}
}
