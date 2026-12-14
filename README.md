# openTools 插件市场

本仓库托管 openTools 插件市场的**索引文件**和**发布包**。

## 文件说明

- `index.json` — 插件索引，包含所有可用插件的元信息和下载地址
- `releases/` — GitHub Releases 托管 `.otp` 发布包

## 插件列表

| 插件 | ID | 版本 | 说明 |
|---|---|---|---|
| 插件市场 | `com.opentools.marketplace` | 1.0.0 | 浏览、安装、更新插件 |
| 定时任务 | `com.opentools.scheduler` | 0.1.0 | 管理定时任务 |
| 超级剪贴板 | `com.opentools.clipboard` | 1.2.0 | 剪贴板历史 |
| 计算稿纸 | `com.opentools.calcpad` | 1.0.0 | 逐行计算 |
| JSON 工具 | `com.opentools.jsontool` | 1.0.0 | JSON 格式化/校验 |
| 插件演示 | `com.opentools.plugindemo` | 1.0.0 | 功能演示 |

## 发布流程

1. 在 `opentools` 仓库中开发插件源码
2. 编译生成 `.otp` 发布包
3. 在本仓库创建 GitHub Release，上传 `.otp` 文件
4. 更新 `index.json` 中的版本号和下载链接

## 索引格式

```json
{
  "version": 1,
  "updatedAt": "2026-12-14T07:15:00Z",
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

## 源码仓库

插件源码位于 [opentools](https://github.com/xuejike/opentools) 仓库的 `plugins-market/` 目录。
