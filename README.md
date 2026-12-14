# openTools 插件市场

openTools 插件市场的官方索引和发布仓库。

## 📦 插件列表

| 插件 | ID | 版本 | 说明 |
|------|-----|------|------|
| 插件市场 | `com.opentools.marketplace` | 1.0.0 | 浏览、安装、更新插件 |
| 定时任务 | `com.opentools.scheduler` | 0.1.0 | 管理定时任务 |
| 超级剪贴板 | `com.opentools.clipboard` | 1.2.0 | 剪贴板历史 |
| 计算稿纸 | `com.opentools.calcpad` | 1.0.0 | 逐行计算 |
| JSON 工具 | `com.opentools.jsontool` | 1.0.0 | JSON 格式化/校验 |
| 插件演示 | `com.opentools.plugindemo` | 1.0.0 | 功能演示 |

## 🚀 快速开始

### 安装插件

1. 在 openTools 应用中打开「插件市场」
2. 浏览或搜索需要的插件
3. 点击「安装」按钮

### 手动安装

从 [Releases](https://github.com/xuejike/opentools-marketplace/releases) 下载 `.otp` 文件，在应用设置中选择「从文件安装」。

## 📝 提交插件

欢迎提交你的插件！请阅读 [贡献指南](CONTRIBUTING.md) 了解详细流程。

### 快速提交

```bash
# 1. Fork 本仓库
# 2. 克隆到本地
git clone https://github.com/your-username/opentools-marketplace.git

# 3. 创建插件目录
mkdir -p plugins/your-plugin-name

# 4. 添加插件文件
#    - plugin.json（必需）
#    - plugin.wasm（必需）
#    - templates/（可选）
#    - README.md（推荐）

# 5. 验证规范
python3 scripts/validate_plugins.py

# 6. 提交 PR
git checkout -b add/your-plugin-name
git add plugins/your-plugin-name
git commit -m "添加插件: your-plugin-name"
git push
```

### 自动检测

提交 PR 后，CI 会自动检测：

- ✅ `plugin.json` 格式和必填字段
- ✅ 版本号符合语义化版本规范
- ✅ 引用的文件存在
- ✅ 模板文件存在
- ✅ 权限声明合理

检测通过后会自动合并并发布。

## 🔧 开发资源

- [插件开发文档](https://github.com/xuejike/opentools/tree/master/docs)
- [插件 API 参考](https://github.com/xuejike/opentools/tree/master/sdk/go/wasmrt)
- [示例插件](https://github.com/xuejike/opentools/tree/master/plugins-market)

## 📊 索引格式

`index.json` 包含所有可用插件的元信息：

```json
{
  "version": 1,
  "updatedAt": "2026-12-14T15:36:00Z",
  "mirror": "https://github.com/xuejike/opentools-marketplace/releases/download",
  "plugins": [
    {
      "id": "com.opentools.marketplace",
      "name": "插件市场",
      "version": "1.0.0",
      "description": "浏览、安装、更新 openTools 插件",
      "author": "openTools Team",
      "license": "MIT",
      "icon": "marketplace",
      "tags": ["系统", "核心"],
      "featured": true,
      "permissions": ["db", "net:*"],
      "download": "https://github.com/xuejike/opentools-marketplace/releases/download/v1.0.0/com.opentools.marketplace-1.0.0.otp",
      "homepage": "https://github.com/xuejike/opentools-marketplace"
    }
  ]
}
```

## 🔄 自动发布流程

1. **PR 提交**：开发者提交插件到 `plugins/` 目录
2. **规范检测**：CI 自动检测插件是否符合规范
3. **自动合并**：检测通过后合并到主分支
4. **自动发布**：创建 GitHub Release 并上传 `.otp` 文件
5. **索引更新**：自动更新 `index.json` 中的下载链接

## 📞 支持

- 提交 [Issue](https://github.com/xuejike/opentools-marketplace/issues)
- 查看 [常见问题](CONTRIBUTING.md#常见问题)

## 📄 许可证

MIT License
