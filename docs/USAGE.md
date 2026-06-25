# 使用文档

## 1. 初始化

第一次使用前执行：

```powershell
.\bin\wb.exe init
```

初始化会创建多词库索引、空的热门词库、四级词库、自定义词库、学习进度、每日计划和易错本。

## 2. 查看词库

```powershell
.\bin\wb.exe list
```

示例输出：

```text
default  默认词库      2010 words
popular  热门单词      0 words
cet4     四级必考词    3320 words
custom   自定义词库    0 words
```

## 3. 生成每日学习计划

直接指定数量：

```powershell
.\bin\wb.exe plan --book default --count 20
.\bin\wb.exe plan --book cet4 --count 30 
```

交互输入数量：

```powershell
.\bin\wb.exe plan --book default
```

规则：

- 系统随机选择未学过的单词。
- 同一天重复生成同一词库计划时，默认复用已有计划。
- 第二天生成新计划时，已经学过的单词会被排除。
- 如需重建当天计划，使用 `--force`。

```powershell    
.\bin\wb.exe plan --book default --count 20 --force
```

如果当天计划已经生成，但还想继续增加单词，使用 `--append`。这里的 `--count` 表示追加数量，不是最终总数。

```powershell
.\bin\wb.exe plan --book default --count 10 --append
.\bin\wb.exe plan --book cet4 --date 2026-06-03 --count 10 --append
```

## 4. 学习

学习当天计划：

```powershell
.\bin\wb.exe study --book default --today
```

学习指定日期计划：

```powershell
.\bin\wb.exe study --book default --date 2026-06-02
```

每天的计划词表是固定的，但每次执行 `study --book default --today` 或 `study --book default --date <日期>` 时，展示顺序都会重新随机打乱。这个打乱只发生在内存中，不会改写 `daily-plans.json`。

反向学习，先显示中文，按空格临时显示音标和英文：

```powershell
.\bin\wb.exe study --book default --today --reverse
.\bin\wb.exe study --book default --date 2026-06-02 --reverse
```
3100
1550 +1380 -175-10-71-67-39-39-32   


键盘操作：

```text
Enter: next
Space: show meaning
.: mistake
q: quit
```

普通模式下，Windows 终端中按住空格显示音标和中文，松开空格恢复英文。反向模式下，按住空格显示音标和英文，松开空格恢复中文。学习时按 `.` 会把当前单词加入易错本；其他终端如果无法识别松开事件，会降级为空格切换显示和隐藏。

## 5. 测试

测试当天计划：

```powershell
.\bin\wb.exe test --book default --today
```

流程：

1. 显示英文单词。
2. 输入你记得的中文含义。
3. 程序显示标准释义。
4. 输入 `y` 表示答对，输入 `n` 表示不会或答错，输入 `s` 跳过，输入 `q` 退出。

答错或不会的单词会写入 `mistakes.json`。

## 6. 历史汇总词本

历史汇总词本来自已经生成过的每日计划。生成或追加计划后，计划里的单词会自动进入历史范围，不需要额外维护 `history.json`。

复习历史计划词：

```powershell
.\bin\wb.exe study --book default --history
.\bin\wb.exe review --book default --history
```

测试历史计划词：

```powershell
.\bin\wb.exe test --book default --history
```

`--history` 不能和 `--today`、`--date`、`--mistakes` 同时使用。

## 7. 易错本

查看易错本：

```powershell
.\bin\wb.exe mistakes
```

测试易错本：

```powershell
.\bin\wb.exe test --book default --mistakes
```

复习易错本：

```powershell
.\bin\wb.exe review --book default --mistakes
```

易错本复习每次都会随机展示顺序。

## 8. 查询单词

```powershell
.\bin\wb.exe search material
.\bin\wb.exe search material --book default
.\bin\wb.exe search abandon --book cet4
```

如果词条包含音标，查询结果会显示 `phonetic`。

## 9. 添加自定义单词

```powershell
.\bin\wb.exe add --book custom --word example --phonetic /ɪɡˈzɑːmpəl/ --explanation 例子 --tags daily,basic
```

也可以交互式输入：

```powershell
.\bin\wb.exe add --book custom
```

第一版只允许向 `custom` 词库写入，避免误改系统词库。

## 数据来源

`wordbooks/cet4.json` 已内置四级词库 3320 条，包含音标。数据来源：[cuttlin/Vocabulary-of-CET-4](https://github.com/cuttlin/Vocabulary-of-CET-4)。

## 10. 查看统计

```powershell
.\bin\wb.exe stats --book default
```

## 11. 校验词库

```powershell
.\bin\wb.exe check
.\bin\wb.exe check --book default
```

校验会检查 JSON 是否可解析、必填字段是否完整、同一词库内是否有重复单词。

## 12. 中文显示

如果 PowerShell 出现乱码，先执行：

```powershell
chcp 65001
$OutputEncoding = [Console]::OutputEncoding = [Text.UTF8Encoding]::UTF8
```

## 13. 低调交互约束

本工具不会输出图片、动画、ASCII Art、音效或弹窗。学习和测试过程只使用纯文本提示。
