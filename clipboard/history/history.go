// Package history 是剪贴板历史的纯逻辑：去重、容量、固定、搜索、预览。
// 不依赖宿主与 wasm，可直接单元测试。
// 支持多种剪贴板格式：文本、HTML、图片、文件列表等。
package history

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/png" // 注册 PNG 解码，用于读取图片尺寸
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// MaxItems 是历史条数上限（固定项不计入淘汰）。
const MaxItems = 100

// PreviewRunes 是预览文本最多保留的字符数。
const PreviewRunes = 50

// Kind 是剪辑的主要类型，决定列表图标与预览方式。
type Kind string

const (
	KindText  Kind = "text"
	KindHTML  Kind = "html"
	KindImage Kind = "image"
	KindFiles Kind = "files"
)

// 常用格式名。与 MyGo transfer 包的 MIME 命名保持一致。
const (
	FormatText     = "text/plain"
	FormatHTML     = "text/html"
	FormatPNG      = "image/png"
	FormatURIList  = "text/uri-list"
	FormatFileList = "application/x-mygo-file-list"
	FormatMarkdown = "text/markdown"
)

// Format 是剪辑的一种表示：格式名 + 原始字节。
type Format struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

// Item 是一条历史记录。
type Item struct {
	ID       string   `json:"id"`
	Kind     Kind     `json:"kind"`               // 主要类型
	Text     string   `json:"text"`               // 完整纯文本（供搜索）
	Preview  string   `json:"preview"`            // 单行预览摘要
	Formats  []Format `json:"formats,omitempty"`  // 全部格式数据
	Files    []string `json:"files,omitempty"`    // 文件路径列表
	At       int64    `json:"at"`                 // Unix 秒
	Pinned   bool     `json:"pinned,omitempty"`
	Hash     string   `json:"hash,omitempty"`     // 内容哈希，用于去重
}

// History 是历史记录列表，最新的在最前。
type History struct {
	Items  []Item `json:"items"`
	NextID int    `json:"nextId"`
}

// ComputeHash 对格式集合计算稳定哈希。
func ComputeHash(formats []Format) string {
	h := sha256.New()
	var lenBuf [8]byte
	for _, f := range formats {
		h.Write([]byte(f.Name))
		h.Write([]byte{0})
		binary.BigEndian.PutUint64(lenBuf[:], uint64(len(f.Data)))
		h.Write(lenBuf[:])
		h.Write(f.Data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Add 添加一条记录。空白文本、与最新一条相同哈希的内容会被忽略；
// 已存在的相同内容会被提到最前（保留固定状态）。返回是否发生了变化。
func (h *History) Add(item Item, now int64) bool {
	// 兼容旧版纯文本调用
	if item.Kind == "" && item.Text != "" && len(item.Formats) == 0 {
		item = FromText(item.Text, now)
	}

	if item.Kind == "" {
		return false
	}

	// 与最新一条相同哈希则忽略
	if len(h.Items) > 0 && h.Items[0].Hash == item.Hash {
		return false
	}

	// 查找已有相同哈希的记录
	pinned := false
	for i, it := range h.Items {
		if it.Hash == item.Hash {
			pinned = it.Pinned
			h.Items = append(h.Items[:i], h.Items[i+1:]...)
			break
		}
	}

	h.NextID++
	item.ID = fmt.Sprintf("c%d", h.NextID)
	item.At = now
	item.Pinned = pinned
	h.Items = append([]Item{item}, h.Items...)
	h.trim()
	return true
}

// FromText 从纯文本创建一条记录（向后兼容）。
func FromText(text string, now int64) Item {
	if strings.TrimSpace(text) == "" {
		return Item{}
	}
	formats := []Format{{Name: FormatText, Data: []byte(text)}}
	return FromFormats(formats, nil, now)
}

// FromFormats 把剪贴板格式归一化为一条记录。
// files 是文件列表的路径（由宿主从系统剪贴板解析），仅用于生成预览。
func FromFormats(formats []Format, files []string, now int64) Item {
	// 过滤空数据
	keep := make([]Format, 0, len(formats))
	for _, f := range formats {
		if len(f.Data) > 0 {
			keep = append(keep, f)
		}
	}
	if len(keep) == 0 && len(files) == 0 {
		return Item{}
	}

	item := Item{
		Formats: keep,
		Files:   files,
		Hash:    ComputeHash(keep),
	}

	// 提取纯文本
	byName := make(map[string][]byte, len(keep))
	for _, f := range keep {
		byName[f.Name] = f.Data
	}
	item.Text = string(byName[FormatText])

	// 确定类型和预览
	switch {
	case len(files) > 0 || len(byName[FormatFileList]) > 0 || len(byName[FormatURIList]) > 0:
		item.Kind = KindFiles
		item.Preview = filesPreview(files)
	case len(byName[FormatPNG]) > 0:
		item.Kind = KindImage
		item.Preview = imagePreview(byName[FormatPNG])
	case len(byName[FormatHTML]) > 0:
		item.Kind = KindHTML
		item.Preview = textPreview(item.Text)
		if item.Preview == "" {
			item.Preview = "HTML 内容"
		}
	default:
		item.Kind = KindText
		item.Preview = textPreview(item.Text)
		if item.Preview == "" {
			item.Preview = "（空文本）"
		}
	}

	return item
}

// textPreview 折叠空白为单行并截断。
func textPreview(s string) string {
	return truncate(strings.Join(strings.Fields(s), " "), PreviewRunes)
}

// imagePreview 读取 PNG 尺寸生成摘要。
func imagePreview(pngData []byte) string {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return "图片"
	}
	return fmt.Sprintf("图片 %d×%d", cfg.Width, cfg.Height)
}

// filesPreview 生成文件列表摘要。
func filesPreview(files []string) string {
	if len(files) == 0 {
		return "文件"
	}
	names := make([]string, 0, min(len(files), 3))
	for _, p := range files[:min(len(files), 3)] {
		names = append(names, filepath.Base(p))
	}
	s := strings.Join(names, "、")
	if len(files) > 3 {
		s += "…"
	}
	return truncate(fmt.Sprintf("%d 个文件：%s", len(files), s), PreviewRunes)
}

// truncate 按 rune 截断，超长补省略号。
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// trim 淘汰最旧的未固定记录，直到不超过上限。
func (h *History) trim() {
	for len(h.Items) > MaxItems {
		removed := false
		for i := len(h.Items) - 1; i >= 0; i-- {
			if !h.Items[i].Pinned {
				h.Items = append(h.Items[:i], h.Items[i+1:]...)
				removed = true
				break
			}
		}
		if !removed {
			return // 全是固定项，不再淘汰
		}
	}
}

// Get 按 ID 取记录。
func (h *History) Get(id string) (Item, bool) {
	for _, it := range h.Items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Remove 删除记录。
func (h *History) Remove(id string) bool {
	for i, it := range h.Items {
		if it.ID == id {
			h.Items = append(h.Items[:i], h.Items[i+1:]...)
			return true
		}
	}
	return false
}

// TogglePin 切换固定状态，固定项排到最前（固定项之间保持原有顺序）。
func (h *History) TogglePin(id string) bool {
	for i := range h.Items {
		if h.Items[i].ID == id {
			h.Items[i].Pinned = !h.Items[i].Pinned
			h.sortPinned()
			return true
		}
	}
	return false
}

// sortPinned 稳定地把固定项移到前面。
func (h *History) sortPinned() {
	pinned := make([]Item, 0, len(h.Items))
	rest := make([]Item, 0, len(h.Items))
	for _, it := range h.Items {
		if it.Pinned {
			pinned = append(pinned, it)
		} else {
			rest = append(rest, it)
		}
	}
	h.Items = append(pinned, rest...)
}

// Clear 清空历史，保留固定项。
func (h *History) Clear() {
	kept := h.Items[:0]
	for _, it := range h.Items {
		if it.Pinned {
			kept = append(kept, it)
		}
	}
	h.Items = kept
}

// Filter 返回包含 query 的记录（忽略大小写）；query 为空返回全部。
// 搜索范围包括预览文本、完整文本和文件路径。
func (h *History) Filter(query string) []Item {
	if query == "" {
		return append([]Item(nil), h.Items...)
	}
	q := strings.ToLower(query)
	var out []Item
	for _, it := range h.Items {
		if strings.Contains(strings.ToLower(it.Preview), q) {
			out = append(out, it)
			continue
		}
		if strings.Contains(strings.ToLower(it.Text), q) {
			out = append(out, it)
			continue
		}
		// 搜索文件路径
		for _, f := range it.Files {
			if strings.Contains(strings.ToLower(f), q) {
				out = append(out, it)
				break
			}
		}
	}
	return out
}

// Preview 返回单行预览：折叠空白，按字符（而非字节）截断。
// 向后兼容，供旧代码使用。
func Preview(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= PreviewRunes {
		return text
	}
	r := []rune(text)
	return string(r[:PreviewRunes]) + "…"
}

// Ago 返回相对时间描述。
func Ago(at, now int64) string {
	d := now - at
	switch {
	case d < 60:
		return "刚刚"
	case d < 3600:
		return fmt.Sprintf("%d 分钟前", d/60)
	case d < 86400:
		return fmt.Sprintf("%d 小时前", d/3600)
	default:
		return fmt.Sprintf("%d 天前", d/86400)
	}
}

// KindIcon 返回类型对应的图标字符。
func KindIcon(kind Kind) string {
	switch kind {
	case KindImage:
		return "🖼️"
	case KindFiles:
		return "📁"
	case KindHTML:
		return "🌐"
	default:
		return "📝"
	}
}
