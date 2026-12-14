# 提交插件指南

欢迎向 openTools 插件市场提交插件！本市场采用 **manifest 模式**，插件开发者只需提交清单文件，无需将二进制包上传到本仓库。

## 📋 工作原理

```
┌─────────────────────────────────────────────────────────────┐
│                    插件开发者的工作流                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  1. 开发插件                                                │
│     └── 编译生成 .otp 文件                                   │
│                                                             │
│  2. 发布 .otp                                               │
│     └── 上传到 GitHub Releases / 自建服务器 / 任意 HTTPS 地址 │
│                                                             │
│  3. 提交 manifest                                           │
│     └── 向本仓库提交 PR，包含插件信息和下载地址               │
│                                                             │
│  4. 自动审核                                                │
│     └── CI 验证 manifest 格式                                │
│                                                             │
│  5. 合并发布                                                │
│     └── 自动更新 index.json，插件上架市场                    │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 📝 提交步骤

### 1. Fork 本仓库

```bash
git clone https://github.com/your-username/opentools-marketplace.git
cd opentools-marketplace
```

### 2. 创建 manifest 文件

在 `manifests/` 目录下创建 JSON 文件，文件名建议使用插件 ID：

```bash
# 例如：manifests/com.example.myplugin.json
```

### 3. 填写 manifest 内容

```json
{
  "id": "com.example.myplugin",
  "name": "我的插件",
  "version": "1.0.0",
  "description": "插件的简短描述",
  "author": "作者名",
  "license": "MIT",
  "icon": "plugin-icon-name",
  "tags": ["工具", "效率"],
  "featured": false,
  "permissions": ["db", "clipboard.read"],
  "download": "https://github.com/your-username/your-plugin/releases/download/v1.0.0/com.example.myplugin-1.0.0.otp",
  "homepage": "https://github.com/your-username/your-plugin"
}
```

### 4. 验证格式

```bash
python3 scripts/validate_manifest.py
```

### 5. 提交 PR

```bash
git checkout -b add/my-plugin
git add manifests/com.example.myplugin.json
git commit -m "添加插件: 我的插件"
git push origin add/my-plugin
```

然后在 GitHub 上创建 Pull Request。

## 📋 Manifest 字段说明

### 必填字段

| 字段 | 类型 | 说明 | 示例 |
|------|------|------|------|
| `id` | string | 插件唯一标识（反向域名格式） | `"com.example.myplugin"` |
| `name` | string | 插件显示名称 | `"我的插件"` |
| `version` | string | 语义化版本号 | `"1.0.0"` |
| `description` | string | 简短描述（建议 50 字以内） | `"一个实用的工具插件"` |
| `author` | string | 作者名 | `"张三"` |
| `download` | string | .otp 文件下载地址（HTTPS） | `"https://..."` |

### 可选字段

| 字段 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| `license` | string | 许可证 | `"MIT"` |
| `icon` | string | 图标名称 | `"puzzle"` |
| `tags` | array | 标签列表 | `[]` |
| `featured` | boolean | 是否推荐 | `false` |
| `permissions` | array | 权限列表 | `[]` |
| `homepage` | string | 项目主页 URL | `""` |

## 🔍 验证规则

CI 会自动检查以下内容：

### 必须通过 ✅

- JSON 格式正确
- 包含所有必填字段
- 版本号符合语义化版本 (x.y.z)
- download URL 以 `.otp` 结尾
- URL 使用 HTTPS
- 插件 ID 不重复

### 建议满足 ⚠️

- 插件 ID 使用反向域名格式
- 包含 tags 便于分类
- 声明 license
- 提供 homepage

## 📦 发布 .otp 文件

### 方式一：GitHub Releases（推荐）

1. 在你的插件仓库创建 Release
2. 上传 `.otp` 文件作为附件
3. 复制下载链接填入 manifest

```
https://github.com/your-username/your-plugin/releases/download/v1.0.0/your-plugin-1.0.0.otp
```

### 方式二：其他托管

任何支持 HTTPS 直接下载的服务都可以：
- 自建服务器
- 云存储（AWS S3、阿里云 OSS 等）
- 其他代码托管平台

**注意**：URL 必须是直接下载链接，不能是网页链接。

## 🔄 更新插件

### 方式一：手动更新（推荐）

发布新版本后，提交 PR 更新 manifest：

```bash
# 1. 创建更新分支
git checkout -b update/my-plugin-v1.1.0

# 2. 编辑 manifest
# 修改 version 和 download 字段
sed -i 's/"version": "1.0.0"/"version": "1.1.0"/' manifests/com.example.myplugin.json
sed -i 's/v1.0.0/v1.1.0/g' manifests/com.example.myplugin.json

# 3. 提交 PR
git add manifests/com.example.myplugin.json
git commit -m "更新插件: 我的插件 v1.1.0"
git push origin update/my-plugin-v1.1.0
```

### 方式二：自动检测更新

本仓库每天自动检测所有 GitHub 托管的插件是否有新版本：

1. 检查 `homepage` 或 `download` URL 中的 GitHub 仓库
2. 获取最新 Release 版本号
3. 与 manifest 中的版本比较
4. 发现更新后自动创建 PR

**前提条件**：
- 插件必须托管在 GitHub
- 使用 GitHub Releases 发布
- Release tag 使用语义化版本格式（如 `v1.1.0` 或 `1.1.0`）

### 更新检查清单

更新 manifest 时，确保：

- ✅ `version` 字段已更新
- ✅ `download` URL 指向新版本
- ✅ 新版本 `.otp` 文件已发布
- ✅ 版本号符合语义化版本规范

## ❓ 常见问题

### Q: 为什么不在本仓库托管 .otp 文件？

A: 采用 manifest 模式有以下优势：
- 仓库体积小，只包含 JSON 清单
- 插件开发者自主管理版本和发布
- 不需要 CI 编译，提交更快
- 支持任意托管方式

### Q: 插件 ID 格式是什么？

A: 建议使用反向域名格式：
- ✅ `com.github.username.pluginname`
- ✅ `com.example.myplugin`
- ❌ `my-plugin`（不推荐）

### Q: 版本号必须遵循语义化版本吗？

A: 是的，必须使用 `x.y.z` 格式：
- ✅ `1.0.0`、`1.2.3`、`2.0.0-beta.1`
- ❌ `v1.0`、`1.0`、`1`

### Q: download URL 有什么要求？

A: 
- 必须使用 HTTPS
- 必须以 `.otp` 结尾
- 必须是直接下载链接（不是网页）

### Q: 审核需要多长时间？

A: CI 自动验证通常在几分钟内完成，人工审核（如有）1-2 个工作日。

## 🔗 参考示例

查看现有 manifest 示例：
- [manifests/com.opentools.marketplace.json](manifests/com.opentools.marketplace.json)

## 📞 需要帮助？

- 提交 [Issue](https://github.com/xuejike/opentools-marketplace/issues)
- 查看 [插件开发文档](https://github.com/xuejike/opentools)
