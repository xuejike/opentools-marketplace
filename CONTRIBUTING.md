# 插件提交指南

欢迎向 openTools 插件市场提交插件！本文档说明插件的规范要求和提交流程。

## 目录结构

每个插件必须放在 `plugins/` 目录下，结构如下：

```
plugins/
└── your-plugin-name/          # 插件目录（使用英文小写名称）
    ├── plugin.json            # 插件清单（必需）
    ├── plugin.wasm            # 编译后的 WASM 文件（必需）
    ├── templates/             # UI 模板目录（可选）
    │   └── main.mgv
    ├── assets/                # 资源文件目录（可选）
    │   └── icon.png
    └── README.md              # 插件说明（推荐）
```

## plugin.json 规范

插件清单文件必须包含以下字段：

```json
{
  "id": "com.yourname.pluginname",     // 必需：插件唯一标识（反向域名格式）
  "name": "插件名称",                   // 必需：显示名称
  "version": "1.0.0",                   // 必需：语义化版本号 (x.y.z)
  "apiVersion": 1,                      // 必需：API 版本
  "main": "plugin.wasm",                // 必需：主 WASM 文件
  "memoryMB": 32,                       // 推荐：内存限制 (MB)
  "description": "插件描述",            // 推荐：简短描述
  "author": "作者名",                   // 推荐：作者
  "license": "MIT",                     // 推荐：许可证
  "logo": "icon-name",                  // 推荐：图标名称
  "tags": ["工具", "效率"],              // 推荐：标签列表
  "featured": false,                    // 可选：是否推荐
  "features": [                         // 必需：功能列表
    {
      "code": "feature-code",           // 必需：功能代码
      "explain": "功能说明",            // 推荐：功能描述
      "cmds": [                         // 必需：触发命令
        {
          "type": "keyword",            // 必需：keyword 或 regex
          "match": "触发词",            // 必需：匹配内容
          "label": "显示标签"           // 必需：显示文本
        }
      ],
      "ui": {                           // 可选：UI 配置
        "mode": "dsl",                  // dsl 或 list
        "templates": ["templates/main.mgv"],  // DSL 模式必需
        "view": "viewName",
        "state": ["state1", "state2"],
        "actions": ["action1", "action2"]
      }
    }
  ],
  "permissions": ["db", "clipboard.read"]  // 可选：权限列表
}
```

## 必填字段说明

| 字段 | 说明 | 示例 |
|------|------|------|
| `id` | 插件唯一标识，建议使用反向域名格式 | `com.github.username.pluginname` |
| `name` | 插件显示名称 | `JSON 工具` |
| `version` | 语义化版本号 | `1.0.0` |
| `apiVersion` | API 版本，当前为 `1` | `1` |
| `main` | 主 WASM 文件路径 | `plugin.wasm` |
| `features` | 功能列表，至少包含一个功能 | 见上方示例 |

## 权限列表

常用权限：

| 权限 | 说明 |
|------|------|
| `db` | 数据库访问 |
| `kv` | KV 存储 |
| `clipboard.read` | 读取剪贴板 |
| `clipboard.write` | 写入剪贴板 |
| `clipboard.watch` | 监听剪贴板变化 |
| `net:*` | 网络访问（所有域名） |
| `net:example.com` | 网络访问（指定域名） |
| `timer` | 定时器 |
| `fs:` | 文件系统访问 |

## 提交流程

1. **Fork 仓库**：Fork `opentools-marketplace` 到个人账户

2. **创建插件目录**：
   ```bash
   git clone https://github.com/your-username/opentools-marketplace.git
   cd opentools-marketplace
   mkdir -p plugins/your-plugin-name
   ```

3. **添加插件文件**：
   - 编译你的插件生成 `plugin.wasm`
   - 创建 `plugin.json` 清单文件
   - 添加模板、资源等文件

4. **本地测试**：
   ```bash
   python3 scripts/validate_plugins.py
   ```

5. **提交 PR**：
   - 创建新分支：`git checkout -b add/your-plugin-name`
   - 提交变更：`git add plugins/your-plugin-name`
   - 推送并创建 Pull Request

6. **等待审核**：
   - CI 会自动检测插件规范
   - 检测通过后合并到主分支
   - 自动发布到 GitHub Releases

## 自动检测规则

CI 会自动检测以下内容：

### 必须通过
- ✅ `plugin.json` 存在且格式正确
- ✅ 包含所有必填字段
- ✅ 版本号符合语义化版本规范
- ✅ `main` 指定的文件存在
- ✅ DSL 模式的模板文件存在
- ✅ 所有 `features` 包含必要字段

### 建议满足
- ⚠️ 插件 ID 使用反向域名格式
- ⚠️ 包含 `README.md` 说明文件
- ⚠️ 功能包含 `explain` 说明
- ⚠️ 权限使用已知权限

## 更新插件

更新插件版本时：

1. 修改 `plugin.json` 中的 `version` 字段
2. 重新编译 `plugin.wasm`
3. 提交 PR，CI 会自动检测并更新索引

## 常见问题

### Q: 插件 ID 格式是什么？
A: 建议使用反向域名格式，如 `com.github.username.pluginname`

### Q: 版本号必须遵循语义化版本吗？
A: 是的，必须使用 `x.y.z` 格式，如 `1.0.0`、`1.2.3-beta.1`

### Q: 可以声明自定义权限吗？
A: 可以，但建议使用已知权限，自定义权限会在检测时产生警告

### Q: 插件大小有限制吗？
A: 单个 `.otp` 文件建议不超过 10MB

## 需要帮助？

- 查看 [插件开发文档](https://github.com/xuejike/opentools/tree/master/docs)
- 提交 [Issue](https://github.com/xuejike/opentools-marketplace/issues)
- 参考 [示例插件](https://github.com/xuejike/opentools/tree/master/plugins-market)
