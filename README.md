# openTools 插件市场

openTools 插件市场的官方索引仓库。采用 **manifest 模式**，插件包托管在 npm 仓库。

## 📦 已收录插件

| 插件 | ID | 版本 | 说明 |
|------|-----|------|------|
| 插件市场 | `com.opentools.marketplace` | 1.0.0 | 浏览、安装、更新插件 |

> 索引数据：[index.json](index.json)

## 🚀 快速开始

### 安装插件

1. 在 openTools 应用中打开「插件市场」
2. 浏览或搜索需要的插件
3. 点击「安装」按钮

### 手动安装

从 npm 下载 `.tgz` 文件，在应用设置中选择「从文件安装」。

## 📝 提交插件

欢迎提交你的插件！插件包托管在 npm，市场只维护 manifest 清单。

### 流程概览

```
1. 开发插件 → 编译 .otp 文件
2. 发布到 npm → npm publish
3. 提交 manifest → 向本仓库提交 PR
4. 自动审核 → CI 验证格式
5. 合并上架 → 自动更新 index.json
6. 自动更新 → 每天检测 npm 新版本
```

### 快速提交

```bash
# 1. Fork 本仓库
# 2. 创建 manifest 文件
cat > manifests/com.example.myplugin.json << 'EOF'
{
  "id": "com.example.myplugin",
  "name": "我的插件",
  "version": "1.0.0",
  "description": "插件描述",
  "author": "作者名",
  "license": "MIT",
  "tags": ["工具"],
  "permissions": [],
  "download": "https://registry.npmjs.org/@your-scope/your-plugin/-/your-plugin-1.0.0.tgz",
  "homepage": "https://github.com/your-username/your-plugin",
  "npm": "@your-scope/your-plugin"
}
EOF

# 3. 验证格式
python3 scripts/validate_manifest.py

# 4. 提交 PR
git checkout -b add/my-plugin
git add manifests/com.example.myplugin.json
git commit -m "添加插件: 我的插件"
git push
```

详细指南请查看 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 📋 Manifest 格式

```json
{
  "id": "com.example.myplugin",
  "name": "我的插件",
  "version": "1.0.0",
  "description": "插件描述",
  "author": "作者名",
  "license": "MIT",
  "icon": "puzzle",
  "tags": ["工具", "效率"],
  "featured": false,
  "permissions": ["db"],
  "download": "https://registry.npmjs.org/@scope/pkg/-/pkg-1.0.0.tgz",
  "homepage": "https://github.com/...",
  "npm": "@scope/pkg"
}
```

### 必填字段

| 字段 | 说明 |
|------|------|
| `id` | 插件唯一标识（反向域名格式） |
| `name` | 显示名称 |
| `version` | 语义化版本号 (x.y.z) |
| `description` | 简短描述 |
| `author` | 作者名 |
| `download` | .otp 文件下载地址（HTTPS） |
| `npm` | npm 包名（用于自动检测更新） |

## 🔄 自动流程

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  PR 提交     │────▶│  CI 验证     │────▶│  合并上架    │
│  manifest   │     │  格式检查    │     │  更新索引    │
└─────────────┘     └─────────────┘     └─────────────┘
```

### 工作流说明

- **validate.yml**：PR 提交时验证 manifest 格式，评论检查结果
- **update-index.yml**：manifest 合并后自动更新 index.json
- **check-updates.yml**：每天自动检测 npm 上的插件更新，创建更新 PR

### 插件更新机制

对于包含 `npm` 字段的插件，系统会：

1. 每天检查 npm registry 上的最新版本
2. 与 manifest 中的版本比较
3. 发现更新后自动创建 PR
4. 合并后 index.json 自动更新

开发者只需 `npm publish` 新版本，无需手动更新 manifest。

## 🔗 相关链接

- [贡献指南](CONTRIBUTING.md) - 详细的提交流程
- [插件开发文档](https://github.com/xuejike/opentools) - 开发自己的插件
- [示例插件](https://github.com/xuejike/opentools/tree/master/plugins-market) - 参考实现

## 📄 许可证

MIT License
