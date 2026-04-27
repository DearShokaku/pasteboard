# 📋 Pasteboard - 剪贴板历史管理工具

一个基于 **Go + Wails + Vue3** 的跨平台本地剪贴板历史管理工具，支持静默后台运行、全局快捷键呼出、模糊搜索等功能。

## ✨ 功能特性

- 🎯 **自动记录**：静默后台运行，自动记录所有复制的纯文本内容
- ⌨️ **全局快捷键**：使用 `Ctrl+Alt+V` 快速呼出搜索界面
- 🔍 **模糊搜索**：支持关键字模糊检索历史记录
- 📋 **一键复制**：点击历史条目自动重新写入剪贴板
- 💾 **本地存储**：所有数据使用本地 JSON 文件存储，保护隐私
- 🗑️ **删除管理**：支持单条删除和清空全部历史
- 🎨 **现代界面**：基于 Vue3 的深色主题现代化界面

## 🛠️ 技术栈

- **后端**：Go 1.21+
- **桌面框架**：Wails v2
- **前端**：Vue 3 + Vite
- **存储**：本地 JSON 文件
- **快捷键**：gohook
- **剪贴板**：atotto/clipboard

## 📦 安装准备

### 1. 安装 Go

从 [Go 官网](https://go.dev/dl/) 下载并安装 Go 1.21 或更高版本。

安装完成后验证：
```bash
go version
```

### 2. 安装 Node.js

从 [Node.js 官网](https://nodejs.org/) 下载并安装 Node.js 18+。

安装完成后验证：
```bash
node --version
npm --version
```

### 3. 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

验证安装：
```bash
wails version
```

### 4. 安装平台依赖

#### Windows
确保已安装 **WebView2 Runtime**（Windows 11 默认已安装）。

## 🚀 快速开始

### 1. 安装项目依赖

首先安装后端依赖：
```bash
go mod tidy
```

然后安装前端依赖：
```bash
cd frontend
npm install
cd ..
```

### 2. 开发模式运行

```bash
wails dev
```

这会启动开发服务器，支持热重载。

### 3. 构建生产版本

```bash
wails build
```

构建完成后，可执行文件位于 `build/bin/` 目录下。

## 📖 使用说明

### 基本操作

1. **启动应用**：运行构建后的可执行文件
2. **复制文本**：正常复制任意文本，应用会自动记录
3. **呼出界面**：按 `Ctrl+Alt+V` 呼出搜索界面
4. **搜索历史**：在搜索框中输入关键字进行模糊搜索
5. **复制记录**：点击历史条目或使用方向键选择后按 `Enter` 复制
6. **删除记录**：鼠标悬停后点击删除按钮，或选中后按 `Delete` 键
7. **隐藏界面**：按 `Escape` 键或点击关闭按钮

### 快捷键

| 快捷键 | 功能 |
|--------|------|
| `Ctrl+Alt+V` | 呼出/隐藏主界面 |
| `Esc` | 隐藏主界面 |
| `↑/↓` | 选择历史记录 |
| `Enter` | 复制选中的记录 |
| `Delete` | 删除选中的记录 |

## 📁 项目结构

```
pasteboard/
├── app.go              # 应用核心逻辑
├── main.go             # 程序入口
├── storage.go          # JSON 存储模块
├── utils.go            # 工具函数
├── go.mod              # Go 依赖配置
├── wails.json          # Wails 项目配置
├── frontend/           # 前端项目
│   ├── package.json    # 前端依赖配置
│   ├── vite.config.js  # Vite 配置
│   ├── index.html      # HTML 入口
│   └── src/
│       ├── main.js     # Vue 入口
│       ├── App.vue     # 主组件
│       └── style.css   # 全局样式
└── build/              # 构建输出
    └── bin/            # 可执行文件
```

## 💾 数据存储

剪贴板历史存储在用户主目录下的 `.pasteboard/history.json` 文件中：

- **Windows**：`C:\Users\<用户名>\.pasteboard\history.json`
- **macOS**：`/Users/<用户名>/.pasteboard/history.json`
- **Linux**：`/home/<用户名>/.pasteboard/history.json`

最多存储 **1000 条** 历史记录，超出时自动删除最旧的记录。

## 🔧 自定义配置

### 修改全局快捷键

编辑 `app.go` 文件中的快捷键注册部分：

```go
hk, err := hotkey.Register(hotkey.Ctrl+hotkey.Alt, 'V')
```

支持的修饰键：`hotkey.Ctrl`, `hotkey.Alt`, `hotkey.Shift`, `hotkey.Win`

### 修改最大历史记录数

编辑 `storage.go` 文件中的 `maxItems` 常量：

```go
maxItems: 1000, // 修改为你需要的数量
```

## 🐛 常见问题

### Q: 应用无法启动？
A: 确保已安装 Go、Node.js 和 Wails CLI，并正确配置了环境变量。

### Q: 快捷键不生效？
A: 
- 检查是否与其他应用的快捷键冲突
- 尝试以管理员身份运行
- 在某些 Linux 发行版上可能需要额外配置

### Q: 如何完全卸载？
A: 
1. 删除应用程序文件
2. 删除 `~/.pasteboard/` 数据目录

## 📄 许可证

MIT License

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

---

**享受你的剪贴板历史管理体验！** 🎉
