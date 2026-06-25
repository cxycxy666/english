# 命令行背单词工具设计文档

## 1. 背景与目标

当前目录已有 `wordbook.json`，用于保存本地单词数据。该文件是 UTF-8 JSON 数组，当前共 2010 条记录，字段结构统一，主要语言方向为 `en -> zh-CN`。

本项目目标是设计一个低调、纯文本、可长期扩展的命令行背单词工具。它优先满足个人在电脑上快速学习、复习、测试和维护词库的需要，后续可以增加多个词库，例如热门单词、四级必考单词、自定义词库等。

核心原则：

- 保持现有 `wordbook.json` 兼容，不强制迁移。
- 优先使用本地 JSON 文件，不引入数据库。
- 命令行界面保持安静、低调、可快速操作。
- 不展示图片、ASCII Art、大面积彩色内容、动画、音效或弹窗。
- 所有中文读写统一使用 UTF-8，避免 PowerShell 中出现乱码。
- 基础学习体验以键盘快速操作为核心：回车切换下一个单词，空格临时显示音标和中文。

## 2. 当前词库事实

现有 `wordbook.json` 的单词条目格式如下：

```json
{
  "id": 1,
  "word": "material",
  "phonetic": "/məˈtɪəriəl/",
  "sourceLanguage": "en",
  "targetLanguage": "zh-CN",
  "explanation": "材料",
  "tags": [],
  "createdAt": 1769393997708
}
```

当前数据状态：

| 项目 | 现状 |
| --- | --- |
| 文件路径 | `D:\GoWorks\src\engilsh\wordbook.json` |
| 数据格式 | JSON 数组 |
| 记录数量 | 2010 |
| 必备字段 | `id`、`word`、`sourceLanguage`、`targetLanguage`、`explanation`、`tags`、`createdAt` |
| 主要语言方向 | `en -> zh-CN` |
| 重复单词 | 当前未发现重复 `word` |
| 标签使用 | 当前 `tags` 暂未使用 |

## 3. 产品范围

### 3.1 MVP 范围

第一版只做本地命令行工具，支持：

- 查看可用词库。
- 选择一个词库开始学习。
- 用户输入每日要背的单词数量，生成当天随机学习计划。
- 明天生成计划时自动排除已经学过的单词，优先从未学习单词中抽取。
- 基础刷词：按回车进入下一个单词；按住空格显示音标和中文释义；松开空格恢复英文。
- 测试模式：对当天计划或指定词库进行测试。
- 测试中不会的单词可以加入易错本。
- 查询单词释义。
- 添加自定义单词。
- 记录学习计划、学习进度、测试结果和易错本。
- 查看简单学习统计。

### 3.2 非目标

第一版不做：

- 网页界面。
- 桌面 GUI。
- 图片、语音、视频或动画展示。
- 联网同步。
- 账号系统。
- 复杂社交、排行榜或打卡功能。
- 自动联网翻译。

## 4. 推荐目录结构

```text
D:\GoWorks\src\engilsh\
  wordbook.json
  wordbooks\
    popular.json
    cet4.json
    custom.json
  wordbooks.index.json
  progress.json
  daily-plans.json
  mistakes.json
  WORDBOOK_CLI_DESIGN.md
```

说明：

| 路径 | 用途 |
| --- | --- |
| `wordbook.json` | 当前默认词库，保持兼容 |
| `wordbooks\popular.json` | 热门单词词库 |
| `wordbooks\cet4.json` | 四级必考词库 |
| `wordbooks\custom.json` | 用户自定义词库 |
| `wordbooks.index.json` | 词库索引，登记所有可用词库 |
| `progress.json` | 本地学习进度 |
| `daily-plans.json` | 每日学习计划 |
| `mistakes.json` | 易错本 |
| `WORDBOOK_CLI_DESIGN.md` | 本设计文档 |

## 5. 数据设计

### 5.1 单词条目

继续使用当前结构作为 v1 标准格式：

```json
{
  "id": 1,
  "word": "material",
  "sourceLanguage": "en",
  "targetLanguage": "zh-CN",
  "explanation": "材料",
  "tags": [],
  "createdAt": 1769393997708
}
```

字段说明：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | number | 是 | 词库内唯一 ID |
| `word` | string | 是 | 单词或短语 |
| `phonetic` | string | 否 | 音标 |
| `sourceLanguage` | string | 是 | 源语言，例如 `en` |
| `targetLanguage` | string | 是 | 目标语言，例如 `zh-CN` |
| `explanation` | string | 是 | 中文释义或说明 |
| `tags` | string[] | 是 | 标签，可用于分类、考试、难度等 |
| `createdAt` | number | 是 | 创建时间，Unix 毫秒时间戳 |

### 5.2 词库索引

新增词库时，建议通过 `wordbooks.index.json` 登记元信息：

```json
[
  {
    "id": "default",
    "name": "默认词库",
    "path": "wordbook.json",
    "description": "当前已有本地词库",
    "enabled": true
  },
  {
    "id": "cet4",
    "name": "四级必考词",
    "path": "wordbooks/cet4.json",
    "description": "大学英语四级高频核心词汇",
    "enabled": true
  }
]
```

字段说明：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | string | 是 | 命令行使用的词库标识 |
| `name` | string | 是 | 展示名称 |
| `path` | string | 是 | 相对当前目录的词库文件路径 |
| `description` | string | 否 | 词库说明 |
| `enabled` | boolean | 是 | 是否启用 |

### 5.3 学习进度

学习进度保存到 `progress.json`，按 `bookId + word` 记录：

```json
[
  {
    "bookId": "cet4",
    "word": "material",
    "plannedAt": "2026-05-28",
    "learnedAt": 1769476216928,
    "seenCount": 2,
    "testCorrectCount": 1,
    "testWrongCount": 1,
    "lastTestedAt": 1769477216928,
    "status": "learning"
  }
]
```

字段说明：

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `bookId` | string | 是 | 所属词库 ID |
| `word` | string | 是 | 单词文本，建议小写后匹配 |
| `plannedAt` | string | 否 | 首次进入每日计划的日期，格式 `YYYY-MM-DD` |
| `learnedAt` | number | 否 | 首次学习时间，Unix 毫秒时间戳 |
| `seenCount` | number | 是 | 学习模式中看到该词的次数 |
| `testCorrectCount` | number | 是 | 测试答对次数 |
| `testWrongCount` | number | 是 | 测试答错或标记不会次数 |
| `lastTestedAt` | number | 否 | 最近测试时间，Unix 毫秒时间戳 |
| `status` | string | 是 | `new`、`planned`、`learning`、`tested`、`mastered` |

### 5.4 每日学习计划

每日学习计划保存到 `daily-plans.json`：

```json
[
  {
    "date": "2026-05-28",
    "bookId": "default",
    "targetCount": 20,
    "words": ["material", "mathematics", "matter"],
    "createdAt": 1769476216928
  }
]
```

规则：

- 用户每天第一次执行计划生成命令时，输入今天要背的单词数量。
- 系统从目标词库中随机抽取未学习过的单词。
- 未学习过的判断依据是 `progress.json` 中没有该 `bookId + word` 的 `learnedAt`。
- 如果未学习单词不足，允许从测试错误或未掌握单词中补足，并在输出中给出简短提示。
- 同一天重复生成同一词库计划时，默认复用当天计划，避免重复抽取。
- 每日计划生成或追加后，计划中的单词会进入历史汇总词本范围。
- 如果用户明确使用 `--force`，才重新生成当天计划。

### 5.5 历史汇总词本

历史汇总词本不单独保存 `history.json`，由现有数据聚合得到：

- 主要来源是 `progress.json` 中同一 `bookId` 且 `plannedAt` 不为空的单词。
- 兼容来源是 `daily-plans.json` 中同一 `bookId` 的所有历史计划单词。
- 聚合时按首次出现顺序去重，并忽略当前词库文件中已经不存在的单词。

### 5.6 易错本

易错本保存到 `mistakes.json`：

```json
[
  {
    "bookId": "default",
    "word": "material",
    "explanation": "材料",
    "wrongCount": 2,
    "addedAt": 1769477216928,
    "lastWrongAt": 1769477216928,
    "resolved": false
  }
]
```

规则：

- 测试中用户标记不会或答错时，可以加入易错本。
- 同一个 `bookId + word` 不重复添加，只增加 `wrongCount` 并更新 `lastWrongAt`。
- 易错本默认参与复习和测试。
- 后续可增加从易错本移除或标记已掌握的命令。

## 6. 命令设计

命令名称可以在实现时统一放到一个可执行入口下，例如 `wordbook` 或 `wb`。本文用 `wb` 作为示例。

### 6.1 查看词库

```text
wb list
```

输出示例：

```text
default  默认词库      2010 words
cet4     四级必考词    0 words
popular  热门单词      0 words
custom   自定义词库    0 words
```

要求：

- 只输出文本。
- 不使用图片、图标或 ASCII Art。
- 默认只显示启用的词库。
- 如果词库文件不存在，显示简短错误信息。

### 6.2 生成每日学习计划

```text
wb plan --book default
wb plan --book cet4
wb plan --book default --count 10 --append
```

交互示例：

```text
book: default
how many words today: 20
created plan: 2026-05-28 default 20 words
```

规则：

- 用户输入当天要背的单词数量。
- 随机抽取未学过单词生成当天计划。
- 明天生成计划时，已经出现在历史计划且有 `learnedAt` 的单词默认排除。
- 同一天同一词库已有计划时，输出现有计划摘要，不重复生成。
- 同一天已有计划但需要增加单词时，使用 `--append` 追加，`--count` 表示追加数量。
- 追加计划时保留原有单词和顺序，只把新抽到的词追加到末尾。
- 支持 `--force` 重新生成当天计划。
- 支持 `--count 20` 跳过交互输入。

### 6.3 开始学习

```text
wb study --book default
wb study --book default --today
wb study --book default --date 2026-06-02
wb study --book default --history
wb study --book default --today --reverse
wb study --book cet4
```

交互示例：

```text
book: default
plan: 2026-05-28
word 1/20

material

Enter: next  Space: show meaning  .: mistake  q: quit
```

按住空格时：

```text
material
/məˈtɪəriəl/
材料
```

松开空格后恢复：

```text
material
```

规则：

- 一次只展示一个单词。
- 默认优先学习当天计划中的单词。
- 传入 `--date <YYYY-MM-DD>` 时，学习对应日期的每日计划。
- 传入 `--history` 时，学习历史汇总词本中的全部单词。
- 每次进入当天计划学习时，按内存随机顺序展示单词，不改写 `daily-plans.json`。
- 每次进入历史汇总词本学习时，按内存随机顺序展示单词，不改写历史数据。
- 按回车直接进入下一个单词，并记录当前单词已学习。
- 按住空格临时显示音标和中文释义。
- 松开空格后隐藏音标和中文释义，只保留英文。
- 按 `.` 将当前单词加入易错本，同一屏内重复按 `.` 不重复计数。
- 传入 `--reverse` 时，正面显示中文释义，按住空格临时显示音标和英文，松开空格后恢复中文。
- 按 `q` 退出学习。
- 学习模式不要求用户判断会不会；判断放到测试模式中完成。
- 每展示一次单词，`seenCount + 1`。
- 首次按回车离开该单词时写入 `learnedAt`。

实现要求：

- 需要使用命令行 raw key 模式监听按键。
- 空格的按下和松开用于切换释义显示状态。
- 如果运行环境无法可靠检测松开空格，则降级为“按一次空格显示答案，再按一次空格隐藏答案”，并在启动时用一行文本提示。
- 屏幕刷新只允许更新当前单词区域，不做全屏动画或醒目效果。

### 6.4 测试

```text
wb test --book default
wb test --book default --today
wb test --book default --history
wb test --mistakes
```

交互示例：

```text
book: default
test 1/20

material
meaning:
>
```

答题后：

```text
answer: 材料
[y] correct  [n] wrong/add mistake  [s] skip  [q] quit
>
```

规则：

- 默认测试当天计划中的单词。
- 用户先看到英文并输入中文含义。
- 输入后显示标准释义。
- 用户按 `y` 表示答对，`testCorrectCount + 1`。
- 用户按 `n` 表示不会或答错，`testWrongCount + 1`，并加入易错本。
- 用户按 `s` 跳过，不改变测试计数。
- 用户按 `q` 退出测试。
- `wb test --history` 测试历史汇总词本中的全部单词。
- `wb test --mistakes` 只测试易错本中 `resolved = false` 的单词。
- 测试输出保持纯文本，不使用颜色或醒目提示。

### 6.5 复习历史汇总词本

```text
wb study --book default --history
wb review --book default --history
wb test --book default --history
```

规则：

- 历史汇总词本来自已经生成或追加过的每日计划。
- `--history` 不能和 `--today`、`--date`、`--mistakes` 同时使用。
- 历史为空时输出 `no history words`。
- 历史复习不新增文件，不改变每日计划，不清空进度。

### 6.6 复习易错本

```text
wb mistakes
wb review --mistakes
```

输出示例：

```text
mistakes: 8
material  wrong: 2
matter    wrong: 1
```

规则：

- `wb mistakes` 列出易错本摘要。
- `wb review --mistakes` 使用学习模式复习易错本。
- 易错本复习每次按内存随机顺序展示单词。
- 易错本复习也遵守回车下一个、空格临时显示音标和释义的交互。

### 6.7 查询单词

```text
wb search material
wb search material --book default
```

输出示例：

```text
material
explanation: 材料
book: default
tags: -
```

规则：

- 默认在所有启用词库中查询。
- 优先精确匹配，后续可增加模糊匹配。
- 多个词库命中时逐条展示，保持简短。

### 6.8 添加单词

```text
wb add --book custom
```

交互示例：

```text
word: example
explanation: 例子
tags: daily,basic
added to custom
```

规则：

- 默认只允许写入 `custom` 词库。
- 如果目标词库不存在，提示先创建或初始化。
- 添加前检查同一词库内是否已有相同 `word`。
- 新增记录自动补全 `id`、`sourceLanguage`、`targetLanguage`、`createdAt`。

### 6.9 查看统计

```text
wb stats
wb stats --book default
```

输出示例：

```text
book: default
total: 2010
planned today: 20
learned total: 40
tested total: 20
mistakes: 8
mastered: 2
```

## 7. 交互与显示约束

命令行输出应遵守以下约束：

- 不显示图片。
- 不使用 ASCII Art。
- 不播放声音。
- 不弹出窗口。
- 不使用动画、闪烁或动态大屏效果。
- 不默认清屏。
- 不输出过长欢迎语。
- 不输出大面积彩色文本。
- 学习模式只刷新当前单词和释义区域，不制造显眼动效。
- 错误信息保持短句，例如 `invalid wordbook file: wordbooks/cet4.json`。
- 中文输出必须保证 UTF-8，必要时提示用户在 PowerShell 中执行 `chcp 65001` 或设置 `$OutputEncoding`。

## 8. 学习、计划与测试规则

### 8.1 每日计划规则

| 场景 | 规则 |
| --- | --- |
| 今天首次生成计划 | 用户输入数量后随机抽取未学过单词 |
| 今天重复生成计划 | 默认复用已有计划 |
| 使用 `--force` | 重新随机生成当天计划 |
| 明天生成计划 | 排除已经学过的单词 |
| 未学习单词不足 | 用未掌握或易错词补足，并提示数量不足 |

### 8.2 学习模式规则

| 用户操作 | 行为 |
| --- | --- |
| `Enter` | 进入下一个单词，并记录当前单词已学习 |
| 按住 `Space` | 显示音标和中文释义 |
| 松开 `Space` | 隐藏音标和中文释义，恢复只显示英文 |
| `.` | 将当前单词加入易错本 |
| `q` | 退出学习 |

### 8.3 测试模式规则

| 用户操作 | 行为 |
| --- | --- |
| 输入中文后回车 | 显示标准释义 |
| `y` | 标记答对 |
| `n` | 标记不会或答错，并加入易错本 |
| `s` | 跳过 |
| `q` | 退出测试 |

状态建议：

| 状态 | 含义 |
| --- | --- |
| `new` | 未进入计划 |
| `planned` | 已进入某天计划 |
| `learning` | 已学习但未稳定掌握 |
| `tested` | 已完成测试 |
| `mastered` | 多次测试正确 |

掌握规则建议：

- 测试答对 `testCorrectCount + 1`。
- 测试答错或不会 `testWrongCount + 1`，并加入易错本。
- 连续多次测试正确后可标记 `mastered`。
- 只学习不测试时，不自动标记 `mastered`。

## 9. 初始化多个词库

后续可以直接初始化多个词库文件：

```text
wordbooks/popular.json
wordbooks/cet4.json
wordbooks/custom.json
```

初始化内容可以是空数组：

```json
[]
```

也可以预置少量核心词，格式必须与 `wordbook.json` 保持一致。

新增词库流程：

1. 在 `wordbooks/` 下创建 JSON 文件。
2. 确保内容是单词条目数组。
3. 在 `wordbooks.index.json` 中添加词库元信息。
4. 执行 `wb list` 确认能被识别。
5. 执行 `wb plan --book <id>` 生成每日计划。
6. 执行 `wb study --book <id> --today` 验证可学习。

## 10. 错误处理

常见错误与处理方式：

| 错误 | 处理 |
| --- | --- |
| 词库索引不存在 | 自动使用 `wordbook.json` 作为 `default` |
| 词库文件不存在 | 输出 `wordbook not found: <path>` |
| JSON 格式错误 | 输出 `invalid json: <path>` |
| 单词缺少必填字段 | 输出 `invalid word item: <word or id>` |
| 添加重复单词 | 输出 `word already exists: <word>` |
| 每日计划不存在 | 提示先执行 `wb plan --book <id>`，或自动询问数量后生成 |
| 进度文件不存在 | 自动创建空进度 |
| 易错本不存在 | 自动创建空易错本 |
| 进度文件损坏 | 提示备份后重建，不覆盖原文件 |
| 终端不支持按键松开事件 | 降级为空格切换显示和隐藏答案 |

## 11. 验收标准

后续实现完成后，应满足：

- 能正确读取现有 `wordbook.json` 的 2010 条数据。
- 能通过 `wb list` 显示默认词库和新增词库。
- 能通过 `wb plan --book default` 输入单词数量并生成当天随机计划。
- 明天再次生成计划时，已经学过的单词默认不会再次进入新计划。
- 能通过 `wb study --book default --today` 学习当天计划。
- 能通过 `wb study --book default --history` 复习历史汇总词本。
- 学习模式中，按回车进入下一个单词。
- 学习模式中，按住空格显示音标和中文释义，松开空格恢复英文；不支持松开事件时可降级为空格切换。
- 能通过 `wb test --book default --today` 测试当天计划。
- 能通过 `wb test --book default --history` 测试历史汇总词本。
- 测试中标记不会或答错的单词会写入 `mistakes.json`。
- 能通过 `wb test --mistakes` 测试易错本。
- 能通过 `wb search material` 查询到 `material`。
- 能把学习结果写入 `progress.json`，把每日计划写入 `daily-plans.json`。
- 能向 `wordbooks/custom.json` 添加新单词。
- 中文释义在 UTF-8 环境下正常显示。
- 重复词、缺字段、非法 JSON 都有低调、清晰的错误提示。
- 命令行输出不包含图片、ASCII Art、醒目动画、音效或弹窗。

## 12. 后续迭代建议

可在 MVP 稳定后再考虑：

- 增加 `--limit` 控制临时学习数量。
- 增加 `--random` 跳过每日计划直接随机学习。
- 增加 `--tag` 按标签学习。
- 增加导入 CSV 或 TXT。
- 增加导出易错本。
- 增加更细的熟练度评分。
- 增加简单的间隔重复算法。
- 增加词库校验命令，例如 `wb check --book cet4`。
- 增加 `wb mistakes --resolved` 查看已解决错词。

## 13. 默认假设

- 设计文档使用 Markdown。
- 文件名固定为 `WORDBOOK_CLI_DESIGN.md`。
- 当前 `wordbook.json` 保持兼容，不强制迁移。
- 新词库优先使用 JSON 文件扩展。
- v1 不做网页、桌面 UI、图片展示或联网同步。
- 命令行体验以低调、不显眼、快速可用为第一优先级。
- 每日计划按本地日期 `YYYY-MM-DD` 计算。
- 学习模式不判断会不会；测试模式负责记录答对、答错和易错本。
