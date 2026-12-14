# 提交插件指南

欢迎向 openTools 插件市场提交插件！本市场采用 **manifest 模式**，插件包托管在 npm 仓库。

## 📋 工作原理

```
┌─────────────────────────────────────────────────────────────┐
│                    插件开发者的工作流                         │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  1. 开发插件                                                │
│     └── 编译生成 .otp 文件                                   │
│                                                             │
│  2. 发布到 npm                                              │
│     └── npm publish 发布 .otp 包                            │
│                                                             │
│  3. 提交 manifest                                           │
│     └── 向本仓库提交 PR，包含插件信息和 npm 包名             │
│                                                             │
│  4. 自动审核                                                │
│     └── CI 验证 manifest 格式                                │
│                                                             │
│  5. 合并发布                                                │
│     └── 自动更新 index.json，插件上架市场                    │
│                                                             │
│  6. 自动更新                                                │
│     └── 每天检测 npm 最新版本，自动创建更新 PR               │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## 📦 发布插件到 npm

### 1. 准备 npm 包

创建 `package.json`：

```json
{
  "name": "@your-scope/your-plugin",
  "version": "1.0.0",
  "description": "插件描述",
  "files": [
    "*.otp"
  ],
  "publishConfig": {
    "access": "public"
  }
}
```

### 2. 编译插件

```bash
# 编译生成 .otp 文件
go run ./scripts/buildmarket -no-install
```

### 3. 发布到 npm

```bash
# 登录 npm
npm login

# 发布
npm publish
```

### 4. 获取下载链接

发布后，.otp 包的下载链接格式为：

```
https://registry.npmjs.org/{package-name}/-/{filename}-{version}.tgz
```

例如：
```
https://registry.npmjs.org/@opentools/marketplace/-/marketplace-1.0.0.tgz
```

## 📝 提交 manifest

### 1. Fork 本仓库

```bash
git clone https://github.com/your-username/opentools-marketplace.git
cd opentools-marketplace
```

### 2. 创建 manifest 文件

在 `manifests/` 目录下创建 JSON 文件：

```bash
# 文件名建议使用插件 ID
# manifests/com.example.myplugin.json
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
  "download": "https://registry.npmjs.org/@your-scope/your-plugin/-/your-plugin-1.0.0.tgz",
  "homepage": "https://github.com/your-username/your-plugin",
  "npm": "@your-scope/your-plugin"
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

## 📋 Manifest 字段说明

### 必填字段

| 字段 | 类型 | 说明 | 示例 |
|------|------|------|------|
| `id` | string | 插件唯一标识（反向域名格式） | `"com.example.myplugin"` |
| `name` | string | 插件显示名称 | `"我的插件"` |
| `version` | string | 语义化版本号 | `"1.0.0"` |
| `description` | string | 简短描述 | `"一个实用的工具插件"` |
| `author` | string | 作者名 | `"张三"` |
| `download` | string | .otp 文件下载地址（HTTPS） | `"https://registry.npmjs.org/..."` |
| `npm` | string | npm 包名（用于自动检测更新） | `"@your-scope/your-plugin"` |

### 可选字段

| 字段 | 类型 | 说明 | 默认值 |
|------|------|------|--------|
| `license` | string | 许可证 | `"MIT"` |
| `icon` | string | 图标名称 | `"puzzle"` |
| `tags` | array | 标签列表 | `[]` |
| `featured` | boolean | 是否推荐 | `false` |
| `permissions` | array | 权限列表 | `[]` |
| `homepage` | string | 项目主页 URL | `""` |

## 🔄 更新插件

### 自动更新（推荐）

只要 manifest 中包含 `npm` 字段，系统会每天自动检测 npm 上的最新版本：

1. 在 npm 发布新版本：`npm publish`
2. 系统自动检测版本变化
3. 自动创建更新 PR
4. 合并后 index.json 自动更新

### 手动更新

也可以手动提交 PR 更新 manifest：

```bash
git checkout -b update/my-plugin-v1.1.0

# 修改 manifest 中的 version 和 download
sed -i 's/"version": "1.0.0"/"version": "1.1.0"/' manifests/com.example.myplugin.json
sed -i 's/-1.0.0.tgz/-1.1.0.tgz/g' manifests/com.example.myplugin.json

git add manifests/com.example.myplugin.json
git commit -m "更新插件: 我的插件 v1.1.0"
git push origin update/my-plugin-v1.1.0
```

## 🔍 验证规则

CI 会自动检查以下内容：

### 必须通过 ✅

- JSON 格式正确
- 包含所有必填字段
- 版本号符合语义化版本 (x.y.z)
- download URL 以 `.tgz` 或 `.otp` 结尾
- URL 使用 HTTPS
- 插件 ID 不重复

### 建议满足 ⚠️

- 插件 ID 使用反向域名格式
- 包含 tags 便于分类
- 声明 license
- 提供 homepage
- 填写 npm 字段（启用自动更新）

## ❓ 常见问题

### Q: 为什么使用 npm 托管？

A: npm 提供了：
- 稳定的版本管理
- 全球 CDN 加速下载
- 自动检测更新
- 成熟的发布工具链

### Q: npm 包名格式是什么？

A: 建议使用 scope 格式：
- ✅ `@your-scope/plugin-name`
- ✅ `@opentools/marketplace`
- ⚠️ `plugin-name`（无 scope，可能冲突）

### Q: 如何发布私有包？

A: 目前市场只接受公开可访问的 npm 包。

### Q: 自动更新多久检测一次？

A: 每天 UTC 00:00 自动检测一次。

## 🔗 参考示例

查看现有 manifest 示例：
- [manifests/com.opentools.marketplace.json](manifests/com.opentools.marketplace.json)

## 📞 需要帮助？

- 提交 [Issue](https://github.com/xuejike/opentools-marketplace/issues)
- 查看 [插件开发文档](https://github.com/xuejike/opentools)
