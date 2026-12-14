# openTools 插件市场

本仓库托管 openTools 插件市场的**索引文件**和**发布包**。

## 文件说明

- `index.json` — 插件索引，包含所有可用插件的元信息和下载地址
- GitHub Releases — 托管 `.otp` 发布包

## 插件列表

| 插件 | ID | 版本 | 说明 |
|---|---|---|---|
| 插件市场 | `com.opentools.marketplace` | 1.0.0 | 浏览、安装、更新插件 |
| 定时任务 | `com.opentools.scheduler` | 0.1.0 | 管理定时任务 |
| 超级剪贴板 | `com.opentools.clipboard` | 1.2.0 | 剪贴板历史 |
| 计算稿纸 | `com.opentools.calcpad` | 1.0.0 | 逐行计算 |
| JSON 工具 | `com.opentools.jsontool` | 1.0.0 | JSON 格式化/校验 |
| 插件演示 | `com.opentools.plugindemo` | 1.0.0 | 功能演示 |

## 自动发布流程

本仓库使用 GitHub Actions 自动构建和发布插件：

### PR 触发 (`build.yml`)

当在 `opentools` 仓库创建 PR 时：
1. 自动从 `opentools` 仓库拉取最新插件源码
2. 编译所有插件生成 `.otp` 文件
3. 构建 `index.json` 索引
4. 在 PR 中评论构建结果

### 发布触发 (`release.yml`)

当 `index.json` 推送到 main/master 分支时：
1. 编译所有插件
2. 创建 GitHub Release 并上传 `.otp` 文件
3. 更新 `index.json` 中的下载链接
4. 自动提交索引更新

## 手动发布

如需手动触发发布：

1. 进入 [Actions](https://github.com/xuejike/opentools-marketplace/actions) 页面
2. 选择「发布插件」工作流
3. 点击「Run workflow」
4. 输入版本号（如 `1.0.0`）

## 索引格式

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

## 数据源 URL

应用市场插件默认从以下地址获取索引：

```
https://raw.githubusercontent.com/xuejike/opentools-marketplace/main/index.json
```

## 源码仓库

插件源码位于 [opentools](https://github.com/xuejike/opentools) 仓库的 `plugins-market/` 目录。
