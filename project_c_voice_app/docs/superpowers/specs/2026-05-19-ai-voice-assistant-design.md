# AI 灵感捕手 — 技术设计文档

> 移动端语音转文字助手：按住录音 → 语音转文字 → DeepSeek 结构化提炼 → 待办事项/灵感卡片

## 1. 系统架构总览

```
┌───────────────────┐     HTTP/REST      ┌─────────────────────────────────────┐
│  Uni-app 客户端   │ ◄──────────────►  │  Go 后端服务                        │
│  (Vue 3)          │    multipart/form  │                                     │
│                   │    -data POST      │  ┌─────────┐  ┌──────────────────┐  │
│  uni.getRecorder  │                    │  │Handler  │  │  Service Layer   │  │
│  Manager()        │                    │  │(路由)   │  │                  │  │
│  → MP3/AAC 16kHz  │                    │  │         │  │  STT Service ────┼───► Groq Whisper API
│  uni.uploadFile() │                    │  │         │  │                  │  │   (OpenAI兼容)
│                   │                    │  │         │  │  LLM Service ────┼───► DeepSeek API
│                   │                    │  │         │  │                  │  │
│                   │                    │  │         │  │  Card Service    │  │
│                   │                    │  └─────────┘  └──────────────────┘  │
│                   │                    │                                     │
└───────────────────┘                    └─────────────────────────────────────┘
```

## 2. 技术栈明细

| 层级 | 技术 | 说明 |
|------|------|------|
| 前端框架 | Uni-app (Vue 3) | 一套代码编译到 iOS/Android |
| 前端录音 | `uni.getRecorderManager()` | 内置 API，不依赖第三方 |
| 前端上传 | `uni.uploadFile()` | HTTP multipart 上传 |
| 后端语言 | Go 1.22+ | 标准库 + 精选第三方包 |
| HTTP 框架 | 标准 `net/http` + `chi` 或 `gin` | 路由 + 中间件 |
| STT 引擎 | Groq Whisper (OpenAI 兼容接口) | `v1/audio/transcriptions` |
| LLM 引擎 | DeepSeek API | 口语 → 结构化 |
| 持久化 | SQLite (go-sqlite3) | 零运维、嵌入式 |
| 音频存储 | 本地文件系统 | 按日期分目录存储 |

## 3. 前端设计 (Uni-app)

### 3.1 录音流程

```
[用户按住按钮] ──► recorderManager.start() ──► 开始录音
                                          采样率: 16000Hz
                                          格式: aac (iOS) / mp3 (Android)
                                          录音中显示波形动画
[用户松开按钮] ──► recorderManager.stop() ──► 临时音频文件就绪
                ──► uni.uploadFile() ──► POST /api/v1/transcribe
                ──► 显示上传进度 / 等待处理结果
```

状态机：

```
IDLE ──(手指按下)──► RECORDING ──(手指松开)──► UPLOADING
  ▲                                               │
  │                                               ▼
  │                                           PROCESSING
  │                                               │
  └────────(展示结果 / 显示错误)───────────────────┘
```

### 3.2 核心页面

- **首页** — 中央大按钮（按住录音），下方展示历史卡片列表
- **卡片详情** — 点击某张卡片查看完整内容，支持编辑、分享、删除
- **历史记录** — 所有已处理的录音列表，按时间倒序

### 3.3 前端状态处理

| 状态 | UI 表现 | 备注 |
|------|---------|------|
| `idle` | 显示 "按住说话" 按钮 | |
| `recording` | 按钮变为红色 + 振幅动画 + 计时 | |
| `uploading` | 上传进度条 / loading 动画 | 可取消 |
| `processing` | "AI 正在提炼..." 动画 | |
| `success` | 弹出提炼后的卡片 / 列表刷新 | |
| `error` | Toast 提示错误原因 + 保留音频重试 | 区分网络 / 格式 / 服务端错误 |

错误场景覆盖：
- 麦克风权限被拒绝 → 引导用户开启权限
- 录音时长 < 1 秒 → 提示 "录音时间太短"
- 录音时长 > 60 秒 → 自动停止（服务端也校验）
- 上传超时 / 网络断开 → 自动重试 2 次后提示
- 服务端返回错误 → 展示具体错误文案

## 4. 后端 API 设计

### 4.1 REST 接口

#### `POST /api/v1/transcribe` — 核心接口：录音 → 文字 → 结构化

请求：`multipart/form-data`
- `audio`: 音频文件 (aac/mp3, max 10MB)
- `filename` (可选): 自定义文件名

响应 200：
```json
{
  "code": 0,
  "data": {
    "id": "uuid",
    "raw_text": "明天下午三点和产品经理开会讨论新版本需求然后别忘了给服务器续费",
    "card": {
      "type": "todo",
      "title": "与产品经理开会",
      "detail": "明天下午三点讨论新版本需求",
      "tags": ["会议", "产品"]
    },
    "duration_sec": 8.5,
    "created_at": "2026-05-19T10:30:00+08:00"
  }
}
```

响应 4xx/5xx：
```json
{
  "code": 40001,
  "message": "音频文件大小超过限制",
  "data": null
}
```

#### `GET /api/v1/cards` — 卡片列表

查询参数：`page`, `page_size`, `type` (todo|idea)

#### `GET /api/v1/cards/:id` — 卡片详情

#### `DELETE /api/v1/cards/:id` — 删除卡片

#### `PATCH /api/v1/cards/:id` — 编辑卡片

### 4.2 后端处理流程

```
POST /api/v1/transcribe
  │
  ├─ 1. 参数校验
  │    ├─ Content-Type: multipart/form-data
  │    ├─ 文件大小 ≤ 10MB
  │    ├─ 格式 in [.mp3, .aac, .m4a, .wav]
  │    └─ 保存到临时目录
  │
  ├─ 2. STT 转写
  │    ├─ 读取音频文件
  │    ├─ 组装 multipart/form-data 请求
  │    ├─ POST Groq API: v1/audio/transcriptions
  │    │   model: whisper-large-v3-turbo
  │    │   response_format: verbose_json
  │    └─ 获取 raw_text
  │
  ├─ 3. DeepSeek 结构化
  │    ├─ System Prompt: [详见 4.3 节]
  │    ├─ User Message: 原始口语文本
  │    ├─ POST DeepSeek API: v1/chat/completions
  │    └─ 解析结构化 JSON
  │
  ├─ 4. 持久化
  │    ├─ 音频文件移至永久存储目录（按日期分区）
  │    ├─ INSERT INTO cards (...)
  │    └─ 返回完整响应
  │
  └─ 5. 错误处理
       ├─ STT 失败: 返回明确错误 "语音识别失败，请重试"
       ├─ LLM 失败: 降级策略 — 只返回 raw_text，card 设为 null
       └─ 内部错误: 统一 500 + 日志记录
```

### 4.3 DeepSeek Prompt 设计

**System Prompt:**
```
你是一位专业的生活助理。用户通过语音输入了杂乱的口语文本，请将其提炼为结构化的灵感卡片或待办事项。

要求：
1. 识别用户意图：这是一项"待办事项(todo)"还是一个"灵感想法(idea)"
2. 提取核心标题：一句话概括（不超过 15 字）
3. 补充详情：在标题基础上补充时间、地点、人物等关键信息
4. 提取 1-3 个标签：用于分类检索
5. 如果文本过于模糊无法提炼，type 设为 "note"，title 取原文前 15 字

始终以 JSON 格式输出，不要包含任何其他文本：
{"type": "todo"|"idea"|"note", "title": "摘要标题", "detail": "详情描述", "tags": ["标签1", "标签2"]}
```

### 4.4 数据库设计

```sql
CREATE TABLE cards (
    id          TEXT PRIMARY KEY,         -- UUID v4
    raw_text    TEXT NOT NULL,            -- STT 原始文字
    card_type   TEXT NOT NULL DEFAULT 'note',  -- todo / idea / note
    title       TEXT NOT NULL DEFAULT '',
    detail      TEXT NOT NULL DEFAULT '',
    tags        TEXT NOT NULL DEFAULT '[]',     -- JSON array 字符串
    audio_path  TEXT NOT NULL DEFAULT '',       -- 音频文件存储路径
    duration    REAL NOT NULL DEFAULT 0,        -- 录音时长(秒)
    created_at  DATETIME NOT NULL DEFAULT (datetime('now')),
    updated_at  DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_cards_created_at ON cards(created_at DESC);
CREATE INDEX idx_cards_type ON cards(card_type);
```

## 5. 项目目录结构

```
project_c_voice_app/
├── frontend/                      # Uni-app 项目
│   ├── pages/
│   │   ├── index/                 # 首页: 录音 + 卡片列表
│   │   └── detail/                # 卡片详情
│   ├── components/
│   │   ├── RecordButton.vue       # 录音按钮组件
│   │   └── CardItem.vue           # 卡片列表项组件
│   ├── utils/
│   │   ├── api.js                 # 封装 uni.request / uni.uploadFile
│   │   └── recorder.js            # 封装 uni.getRecorderManager
│   ├── App.vue
│   ├── main.js
│   ├── pages.json
│   └── manifest.json
│
├── backend/                       # Go 项目
│   ├── cmd/
│   │   └── server/
│   │       └── main.go            # 入口: 加载配置, 启动 HTTP
│   ├── internal/
│   │   ├── config/
│   │   │   └── config.go          # YAML/ENV 配置结构
│   │   ├── handler/
│   │   │   ├── transcribe.go      # POST /api/v1/transcribe
│   │   │   └── card.go            # CRUD /api/v1/cards
│   │   ├── service/
│   │   │   ├── stt.go             # 调用 Groq Whisper
│   │   │   ├── llm.go             # 调用 DeepSeek
│   │   │   └── card.go            # 卡片业务逻辑
│   │   ├── model/
│   │   │   └── card.go            # Card 结构体 + DB 操作
│   │   └── middleware/
│   │       ├── cors.go
│   │       ├── logger.go
│   │       └── recover.go
│   ├── go.mod
│   └── go.sum
│
├── docs/superpowers/specs/
│   └── 2026-05-19-ai-voice-assistant-design.md
│
└── .gitignore
```

## 6. 配置与环境变量

```env
# 服务配置
HTTP_PORT=8080

# 音频存储路径
AUDIO_STORAGE_PATH=./data/audio

# 数据库
DB_PATH=./data/voice_app.db

# Groq (STT)
GROQ_API_KEY=your_groq_api_key
GROQ_BASE_URL=https://api.groq.com/openai
GROQ_MODEL=whisper-large-v3-turbo

# DeepSeek (LLM)
DEEPSEEK_API_KEY=your_deepseek_api_key
DEEPSEEK_BASE_URL=https://api.deepseek.com
DEEPSEEK_MODEL=deepseek-chat

# 请求超时
STT_TIMEOUT_SEC=30
LLM_TIMEOUT_SEC=30
```

## 7. 错误代码表

| Code | 含义 | HTTP 状态码 |
|------|------|------------|
| 0 | 成功 | 200 |
| 40001 | 文件大小超限 | 400 |
| 40002 | 不支持的音频格式 | 400 |
| 40003 | 录音时长无效 (< 1s) | 400 |
| 40101 | 无麦克风权限 | 403 |
| 50001 | STT 服务调用失败 | 502 |
| 50002 | LLM 服务调用失败 | 502 |
| 50003 | 内部处理错误 | 500 |

## 8. 边界与异常场景

### 8.1 音频文件级
- 空文件 / 静音文件 → 返回 "未检测到有效语音"
- 格式异常（伪 mp3）→ 校验魔数头，拒绝非音频文件
- 采样率不足 → Groq 支持自动重采样，无需前端强约束

### 8.2 STT 级
- Groq API 超时 → 重试 1 次，仍失败则返回 50001
- Groq 返回空文本 → 返回 "未能识别语音内容"
- Groq API 限流 (429) → 指数退避重试

### 8.3 LLM 级
- DeepSeek 输出非 JSON → 重试 1 次，仍失败则降级返回 raw_text
- DeepSeek 输出 JSON 但缺少字段 → 默认填充空值，不阻塞
- DeepSeek 超时 → 降级返回 raw_text

### 8.4 前端级
- 用户快速连续点击 → 防抖处理，录音中禁用按钮
- 切换到后台录音中断 → uni-app 自动触发 `onStop`，按正常流程上传
- 上传中途退出页面 → 取消上传，清理临时文件
- 弱网环境 → 上传超时 15s，自动重试 2 次

## 9. 非功能性需求

- **响应速度**: 端到端（松手 → 展示卡片）目标 ≤ 3 秒（含 Groq STT + DeepSeek LLM）
- **并发**: Go 后端通过 goroutine 处理并发请求，SQLite 写锁通过 WAL 模式缓解
- **安全性**: 音频文件上传大小校验 + Content-Type 校验；API 可加简单 Token 鉴权
- **可扩展**: STT 和 LLM 服务通过接口抽象，可无缝切换供应商

## 10. 里程碑建议

| 阶段 | 内容 | 预估工时 |
|------|------|---------|
| M1 | Go 后端框架搭建 + 核心 transcribe 流程（STT + LLM 串联） | 2 天 |
| M2 | Uni-app 前端录音 + 上传 + 结果展示 | 2 天 |
| M3 | 卡片 CRUD + 历史列表 + 详情页 | 1 天 |
| M4 | 错误处理、边界场景打磨 + 联调 | 1 天 |
| M5 | 真机测试 + 性能优化 | 1 天 |
