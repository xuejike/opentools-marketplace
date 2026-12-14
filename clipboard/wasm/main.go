// Command wasm 是"超级剪贴板"内置插件的 wasm 入口。
//
// 构建：GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o plugin.wasm ./wasm
// 剪贴板历史存放在插件私有 KV（db.kv.*）；读写剪贴板通过 clipboard.* 宿主方法，
// 需要 clipboard.read / clipboard.write 权限，监听变化需要 clipboard.watch。
//
// 支持多种剪贴板格式：文本、HTML、图片（PNG）、文件列表等。
// 参考 openDitto 的 watcher 实现，使用 clipboard.readFormats/writeFormats 进行多格式读写。
package main

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/xuejike/opentools/plugins/clipboard/history"
	"github.com/xuejike/opentools/sdk/go/wasmrt"
)

const kvKey = "history"

// cacheSize 是宿主侧缓存的最新历史条数。
const cacheSize = 10

// submitRecent 把最新 limit 条历史作为 list 结果提交给宿主（用作缓存）。
func submitRecent(limit int) {
	now := time.Now().Unix()
	out := []map[string]any{}
	for i, it := range hist.Filter("") {
		if i >= limit {
			break
		}
		out = append(out, itemToListItem(it, now))
	}
	wasmrt.Results(out)
}

// itemToListItem 将历史记录转为列表展示项。
func itemToListItem(it history.Item, now int64) map[string]any {
	item := map[string]any{
		"id":      it.ID,
		"title":   it.Preview,
		"desc":    history.Ago(it.At, now),
		"icon":    history.KindIcon(it.Kind),
		"kind":    string(it.Kind),
	}
	// 为图片类型生成缩略图（直接使用已有的 PNG 数据）
	if it.Kind == history.KindImage {
		for _, f := range it.Formats {
			if f.Name == history.FormatPNG {
				// 直接编码为 base64 data URI，由 UI 层缩放显示
				item["thumbnail"] = "data:image/png;base64," + base64Encode(f.Data)
				break
			}
		}
	}
	return item
}

// base64Encode 将字节切片编码为 base64 字符串。
func base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

var (
	app  *wasmrt.App
	hist history.History
)

func main() {}

func init() {
	app = wasmrt.NewApp()
	app.Set("query", "")
	app.Set("items", []any{})
	app.Set("count", 0)

	app.OnEnterFn = func(wasmrt.Enter) error {
		if err := load(); err != nil {
			wasmrt.Log(2, "读取历史失败: "+err.Error())
		}
		app.Set("query", "")
		render()
		return nil
	}

	// list 模式：快速激活时按查询词返回结果
	app.OnSearchFn = func(q string) error {
		if err := load(); err != nil {
			return err
		}
		now := time.Now().Unix()
		var out []map[string]any
		for _, it := range hist.Filter(q) {
			out = append(out, itemToListItem(it, now))
		}
		wasmrt.Results(out)
		return nil
	}

	// 剪贴板变化：由宿主按 clipboard.watch 权限投递
	// 使用多格式 API 读取全部内容（文本、HTML、图片、文件等）
	app.OnEventKind("clipboard.change", func(wasmrt.Event) error {
		item, err := readClipboardFormats()
		if err != nil {
			wasmrt.Log(2, "读取剪贴板失败: "+err.Error())
			return nil // 不阻断事件处理
		}
		if item.Kind == "" {
			return nil // 无有效内容
		}
		if err := load(); err != nil {
			return err
		}
		if hist.Add(item, time.Now().Unix()) {
			if err := save(); err != nil {
				return err
			}
			render()
			// 保存后刷新宿主侧缓存：只提交最新 N 条，供快捷键激活时秒开
			submitRecent(cacheSize)
		}
		return nil
	})

	app.OnChange("query", func(json.RawMessage) error {
		render()
		return nil
	})

	// 选中回贴：恢复全部格式到剪贴板
	app.Action("select", func(args []json.RawMessage) error {
		it, ok := byArg(args)
		if !ok {
			return nil
		}
		return writeClipboardFormats(it)
	})
	app.Action("pin", func(args []json.RawMessage) error {
		if id, ok := idArg(args); ok && hist.TogglePin(id) {
			render()
			return save()
		}
		return nil
	})
	app.Action("delete", func(args []json.RawMessage) error {
		if id, ok := idArg(args); ok && hist.Remove(id) {
			render()
			return save()
		}
		return nil
	})
	app.Action("clear", func([]json.RawMessage) error {
		hist.Clear()
		render()
		return save()
	})
}

// readClipboardFormats 使用多格式 API 读取剪贴板内容。
// 优先使用 clipboard.readFormats，失败时回退到 clipboard.readText。
func readClipboardFormats() (history.Item, error) {
	// 尝试多格式读取
	var resp struct {
		Formats []history.Format `json:"formats"`
		Files   []string         `json:"files"`
	}
	err := wasmrt.Call("clipboard.readFormats", nil, &resp)
	if err == nil && len(resp.Formats) > 0 {
		return history.FromFormats(resp.Formats, resp.Files, time.Now().Unix()), nil
	}

	// 回退到纯文本读取（兼容旧宿主版本）
	var r struct {
		Text string `json:"text"`
	}
	if err := wasmrt.Call("clipboard.readText", nil, &r); err != nil {
		return history.Item{}, err
	}
	return history.FromText(r.Text, time.Now().Unix()), nil
}

// writeClipboardFormats 将历史记录的全部格式写回剪贴板。
// 优先使用 clipboard.writeFormats，失败时回退到 clipboard.writeText。
func writeClipboardFormats(it history.Item) error {
	// 尝试多格式写入
	if len(it.Formats) > 0 {
		err := wasmrt.Call("clipboard.writeFormats", map[string]any{
			"formats": it.Formats,
		}, nil)
		if err == nil {
			return nil
		}
		// 如果宿主不支持多格式写入，回退到纯文本
		if wasmrt.IsUnsupported(err) {
			wasmrt.Log(1, "宿主不支持多格式写入，回退到纯文本")
		}
	}

	// 回退到纯文本写入
	text := it.Text
	if text == "" {
		// 从格式中提取纯文本
		for _, f := range it.Formats {
			if f.Name == history.FormatText {
				text = string(f.Data)
				break
			}
		}
	}
	if text == "" {
		return nil // 无文本内容
	}
	return wasmrt.Call("clipboard.writeText", map[string]string{"text": text}, nil)
}

func idArg(args []json.RawMessage) (string, bool) {
	if len(args) == 0 {
		return "", false
	}
	var id string
	if err := json.Unmarshal(args[0], &id); err != nil {
		return "", false
	}
	return id, true
}

func byArg(args []json.RawMessage) (history.Item, bool) {
	id, ok := idArg(args)
	if !ok {
		return history.Item{}, false
	}
	return hist.Get(id)
}

// render 按当前查询词刷新界面状态。
func render() {
	now := time.Now().Unix()
	items := []any{}
	for _, it := range hist.Filter(app.String("query")) {
		item := map[string]any{
			"id":      it.ID,
			"preview": it.Preview,
			"ago":     history.Ago(it.At, now),
			"pinned":  it.Pinned,
			"kind":    string(it.Kind),
			"icon":    history.KindIcon(it.Kind),
		}
		// 为图片类型生成缩略图（直接使用已有的 PNG 数据）
		if it.Kind == history.KindImage {
			for _, f := range it.Formats {
				if f.Name == history.FormatPNG {
					item["thumbnail"] = "data:image/png;base64," + base64Encode(f.Data)
					break
				}
			}
		}
		items = append(items, item)
	}
	app.Set("items", items)
	app.Set("count", len(items))
}

func load() error {
	var out struct {
		Value json.RawMessage `json:"value"`
	}
	if err := wasmrt.Call("db.kv.get", map[string]string{"key": kvKey}, &out); err != nil {
		return err
	}
	hist = history.History{}
	if len(out.Value) == 0 || string(out.Value) == "null" {
		return nil
	}
	return json.Unmarshal(out.Value, &hist)
}

func save() error {
	return wasmrt.Call("db.kv.set", map[string]any{"key": kvKey, "value": hist}, nil)
}
