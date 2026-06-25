# Wordbook CLI

Wordbook CLI 是一个低调的本地命令行背单词工具。它使用纯文本交互，不展示图片、动画、ASCII Art、音效或弹窗，适合在终端里安静地背单词。

当前项目默认读取根目录下的 `wordbook.json`，并支持后续扩展多个词库，例如热门单词、四级必考词、自定义词库等。

## 功能

- 查看词库：`wb list`
- 生成每日随机学习计划：`wb plan --book default --count 20`
- 追加当天学习计划：`wb plan --book default --count 10 --append`
- 四级词库：`wb plan --book cet4 --count 30`
- 学习当天计划：`wb study --book default --today`
- 学习指定日期计划：`wb study --book default --date 2026-06-02`
- 复习历史计划词：`wb study --book default --history`
- 每次学习当天计划都会随机展示顺序，计划文件本身不变
- 学习交互：回车进入下一个单词，空格临时显示音标和中文释义，`.` 加入易错本
- 反向学习：`wb study --book default --today --reverse` 显示中文，空格显示音标和英文
- 测试当天计划：`wb test --book default --today`
- 测试历史计划词：`wb test --book default --history`
- 答错或不会的词自动进入易错本：`mistakes.json`
- 复习易错本：`wb review --book default --mistakes`，每次随机顺序展示
- 复习历史汇总词本：`wb review --book default --history`
- 查询单词：`wb search material`
- 添加自定义词：`wb add --book custom --word example --phonetic /ɪɡˈzɑːmpəl/ --explanation 例子`
- 查看统计：`wb stats --book default`

## 快速开始

```powershell
go build -o bin/wb.exe ./cmd/wb
.\bin\wb.exe init
.\bin\wb.exe list
.\bin\wb.exe plan --book default --count 20
.\bin\wb.exe plan --book default --count 10 --append
.\bin\wb.exe study --book default --today
.\bin\wb.exe study --book default --history
```

如果 PowerShell 中文显示异常，可以先执行：

```powershell
chcp 65001
$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::UTF8
```

## 项目结构

```text
cmd/wb/                 CLI 入口
internal/app/           学习计划、进度、易错本业务逻辑
internal/cli/           命令解析和命令实现
internal/store/         JSON 数据读写
internal/terminal/      终端学习交互
docs/USAGE.md           使用文档
scripts/package.ps1     Windows 打包脚本
wordbook.json           默认词库
WORDBOOK_CLI_DESIGN.md  设计文档
```

## 数据文件

运行 `wb init` 后会生成：

- `wordbooks.index.json`：词库索引
- `wordbooks/popular.json`：热门单词词库
- `wordbooks/cet4.json`：四级必考词库
- `wordbooks/custom.json`：自定义词库
- `progress.json`：学习进度
- `daily-plans.json`：每日学习计划
- `mistakes.json`：易错本

`wordbooks/cet4.json` 已内置四级词库 3320 条，包含音标。数据来源：[cuttlin/Vocabulary-of-CET-4](https://github.com/cuttlin/Vocabulary-of-CET-4)。

## 打包

```powershell
.\scripts\package.ps1
```

产物：

- `bin/wb.exe`
- `dist/wordbook-cli-windows-amd64.zip`

## 许可证

MIT
