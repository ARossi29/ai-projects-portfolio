# AI Knowledge Base Q&A — Technical Design Spec

## 1. Project Overview

企业级 AI 知识库问答助手 Web 端，用户输入问题 → Go 后端执行 RAG 检索（余弦相似度向量匹配）→ 调用 DeepSeek 官方 API 生成回答 → SSE 流式回传 → Vue 3 前端渲染 Markdown 打字机效果。

**核心范围：** 多轮对话（单会话，无持久化会话列表）+ Markdown 渲染 + 流式打字机。

---

## 2. System Architecture

```
┌─────────────────┐     SSE Stream      ┌─────────────────────┐     HTTP/Streaming     ┌────────────────┐
│   Vue 3 Frontend │  ◄───────────────  │   Go Backend (Gin)  │  ◄──────────────────  │  DeepSeek API  │
│                  │                    │                     │                       │                │
│  ChatInput       │  POST /api/chat    │  Handler → Service  │  POST /chat/completions│  deepseek-chat │
│  ChatMessage     │  ────────────────►  │    → Retriever      │  ──────────────────►  │                │
│  ChatWindow      │   {question,       │    → LLM Client     │                       │                │
│  useChat (SSE)   │    session_id}     │                     │                       │                │
└─────────────────┘                    └─────────────────────┘                       └────────────────┘
```

**端口规划：**
- 前端 Dev Server: `localhost:5173` (Vite 默认)
- 后端 API Server: `localhost:8080`

**跨域策略：** 后端通过 CORS 中间件允许前端来源访问。

---

## 3. Backend Design (Go + Gin)

### 3.1 目录结构

```
backend/
├── main.go                # 入口：启动服务、注册路由、加载配置
├── go.mod
├── go.sum
├── config/
│   └── config.go          # 环境变量/配置加载
├── model/
│   └── types.go           # 共享类型定义
├── handler/
│   └── chat.go            # HTTP handler + SSE 响应
├── service/
│   └── chat.go            # 核心编排：RAG → Prompt → LLM 调用
├── retriever/
│   └── retriever.go       # 向量检索：mock embedding + 余弦相似度
└── llm/
    └── deepseek.go        # DeepSeek API 流式调用客户端
```

### 3.2 分层职责

| 层 | 职责 | 关键行为 |
|---|---|---|
| **Handler** | HTTP 协议处理 | 解析 JSON 请求，设置 SSE 响应头，从 Context 读取流并转发 Event |
| **Service** | 业务编排 | 调用 Retriever 检索上下文，组装 System Prompt + 历史 + 上下文 + 用户问题，调用 LLM Client |
| **Retriever** | 向量检索 | 维护预定义知识文档集合，运行时对用户问题 mock 向量，余弦相似度 Top-K 筛选 |
| **LLM Client** | 外部 API 调用 | 构造 DeepSeek `/chat/completions` 请求，解析 `stream=true` 响应行，逐 token 写入 channel |

### 3.3 API 定义

**POST /api/chat**

请求体：
```json
{
  "question":     "string",
  "session_id":   "string"
}
```

响应：SSE (text/event-stream)

Event 协议：
```
// 每个 token 一个事件
event: token
data: {"token": "你好"}

// 全部完成
event: done
data: [DONE]

// 错误
event: error
data: {"error": "调用 DeepSeek 服务超时，请稍后重试"}

// 知识库引用（可选增强）
event: references
data: {"sources": ["员工手册_v3.2.pdf", "入职流程_2026.docx"]}
```

### 3.4 SSE 实现要点

```go
func (h *ChatHandler) Handle(c *gin.Context) {
    // 1. 设置 SSE 响应头
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    // 2. 从请求 context 监听客户端断开
    ctx := c.Request.Context()

    // 3. 启动 Service 层，返回 token channel
    tokenCh, errCh := h.service.Process(ctx, req)

    // 4. 逐 token 写入 ResponseWriter
    for {
        select {
        case tok, ok := <-tokenCh:
            if !ok { goto done }
            fmt.Fprintf(c.Writer, "event: token\ndata: {\"token\":%q}\n\n", tok)
            c.Writer.Flush()
        case err := <-errCh:
            // 发送 error 事件
        case <-ctx.Done():
            return // 客户端断开
        }
    }
}
```

注意：使用 `c.Writer.Flush()` 确保每个 token 立即发送，而非由缓冲区延迟批量发送。

### 3.5 CORS 中间件

```go
func CORSMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin",  config.AllowedOrigin)
        c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}
```

`config.AllowedOrigin` 默认 `http://localhost:5173`，通过环境变量 `ALLOWED_ORIGIN` 可配置。

### 3.6 RAG 检索模块

```go
type Document struct {
    ID      string
    Content string
    Vector  []float64 // 预定义的 mock embedding
}

type Retriever struct {
    documents []Document
}

func (r *Retriever) Query(ctx context.Context, question string, topK int) []string {
    queryVec := mockEmbed(question) // 固定维度的 mock 向量
    var scored []scoredDoc
    for _, doc := range r.documents {
        sim := cosineSimilarity(queryVec, doc.Vector)
        scored = append(scored, scoredDoc{doc, sim})
    }
    sort.Slice(scored, ...)     // 降序
    // 取 topK 返回 content
}
```

知识文档为 5-8 份预置的企业场景文本（如公司制度、产品 FAQ、技术文档片段），覆盖不同主题以保证检索可验证。

### 3.7 多轮对话上下文

```go
type Session struct {
    ID      string
    History []Message  // [{role, content}, ...]
}

// 内存 session 池，由 service 持有
sessions sync.Map // map[string]*Session

// 每次请求：追加用户消息 → RAG + 组装完整 prompt → LLM → 追加助手消息
func (s *ChatService) Process(ctx context.Context, req ChatRequest) (<-chan string, <-chan error) {
    session := s.getOrCreateSession(req.SessionID)
    session.History = append(session.History, Message{Role: "user", Content: req.Question})

    contextDocs := s.retriever.Query(ctx, req.Question, 3)
    fullPrompt := s.buildPrompt(session.History, contextDocs)

    // 调用 LLM 并流式返回...
    // 收到完整回复后追加到 session.History
}
```

会话窗口上限：保留最近 N 轮（建议 10 轮），超出后丢弃最早的历史消息。

### 3.8 Go 依赖

| 包 | 用途 |
|---|---|
| `github.com/gin-gonic/gin` | HTTP 框架 |
| `github.com/joho/godotenv` | 环境变量加载 |

> 轻量设计：不使用额外依赖实现 SSE（Gin 的 `c.SSEvent` 也可行，但手写 `fmt.Fprintf + Flush` 更可控）。

---

## 4. Frontend Design (Vue 3 + Vite + TypeScript)

### 4.1 目录结构

```
frontend/
├── index.html
├── package.json
├── vite.config.ts
├── src/
│   ├── main.ts
│   ├── App.vue              # 根组件：布局框架
│   ├── style.css             # 全局样式（CSS variables）
│   ├── types/
│   │   └── index.ts          # Message, Session 类型
│   ├── composables/
│   │   └── useChat.ts        # SSE 连接 + 对话状态管理
│   ├── components/
│   │   ├── ChatWindow.vue    # 消息列表 + 自动滚动
│   │   ├── ChatMessage.vue   # 单条消息气泡（问答区分样式 + Markdown 渲染）
│   │   └── ChatInput.vue     # 底部输入框 + 发送按钮
│   └── assets/
│       └── logo.svg
```

### 4.2 组件树

```
App.vue
└── div.chat-container
    ├── header (标题栏：logo + "AI 知识库" + 新对话按钮)
    ├── ChatWindow.vue
    │   └── ChatMessage.vue (v-for message in messages)
    │       ├── .message-question (用户问题，纯文本)
    │       └── .message-answer  (AI 回答，Markdown 渲染)
    └── ChatInput.vue
        ├── textarea (或 contenteditable div)
        └── button.send
```

### 4.3 SSE 客户端 (useChat.ts)

```typescript
export function useChat() {
  const messages = ref<Message[]>([])
  const sessionId = ref(crypto.randomUUID())
  const isStreaming = ref(false)

  async function send(question: string) {
    // 1. 追加用户消息
    messages.value.push({ role: 'user', content: question })
    // 2. 创建占位的助理消息（内容渐增）
    const assistantMsg: Message = { role: 'assistant', content: '' }
    messages.value.push(assistantMsg)
    isStreaming.value = true

    // 3. POST 请求建立 SSE
    const response = await fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ question, session_id: sessionId.value }),
    })

    // 4. 通过 ReadableStream 读取 SSE
    const reader = response.body!.getReader()
    const decoder = new TextDecoder()
    let buffer = ''

    while (true) {
      const { done, value } = await reader.read()
      if (done) break

      buffer += decoder.decode(value, { stream: true })
      // 解析 SSE 事件行
      const events = buffer.split('\n\n')
      buffer = events.pop() || ''

      for (const event of events) {
        const lines = event.split('\n')
        const eventType = lines.find(l => l.startsWith('event:'))?.slice(6).trim()
        const dataLine  = lines.find(l => l.startsWith('data:'))?.slice(5).trim()

        if (eventType === 'token') {
          const { token } = JSON.parse(dataLine!)
          assistantMsg.content += token
        } else if (eventType === 'done') {
          isStreaming.value = false
        } else if (eventType === 'error') {
          // 显示错误
          assistantMsg.content = `**错误：** ${JSON.parse(dataLine!).error}`
          isStreaming.value = false
        }
      }
    }
    isStreaming.value = false
  }

  function newSession() {
    sessionId.value = crypto.randomUUID()
    messages.value = []
  }

  return { messages, isStreaming, send, newSession }
}
```

关键设计：使用 `fetch` + `ReadableStream` 而非浏览器 `EventSource` API，因为 EventSource 不支持 POST 请求，而我们的接口设计为 POST。

### 4.4 Markdown 渲染

ChatMessage 组件中对 assistant 消息使用 `marked` + `highlight.js`：

```vue
<template>
  <div :class="['message', role]">
    <div v-if="role === 'user'" class="content-plain">{{ content }}</div>
    <div v-else class="content-markdown" v-html="renderedHTML"></div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github.css'

// marked 配置代码高亮
marked.setOptions({
  highlight(code: string, lang: string) {
    if (lang && hljs.getLanguage(lang))
      return hljs.highlight(code, { language: lang }).value
    return hljs.highlightAuto(code).value
  }
})

const props = defineProps<{ content: string; role: string }>()
const renderedHTML = computed(() => marked.parse(props.content))
</script>
```

### 4.5 打字机效果

打字机效果天然由流式 SSE 实现：前端逐 token 追加到 `assistantMsg.content`，Vue 的响应式系统驱动 DOM 更新，marked 重新渲染 Markdown。无需额外的定时器或字符级动画。

注意点：如果逐 token 重新解析 Markdown 有性能开销，可改为仅在最终消息上渲染一次，流式期间显示原始文本 —— 但实测 marked 解析小段文本性能足够，先做简单方案。

### 4.6 前端依赖

| 包 | 用途 |
|---|---|
| `vue` | 框架 |
| `marked` | Markdown → HTML |
| `highlight.js` | 代码语法高亮 |
| `@types/node` | 构建类型 |

---

## 5. Data Flow — 完整请求生命周期

```
1. 用户输入问题，点击发送
2. useChat.send() 追加用户消息到列表，创建空助理消息占位
3. fetch POST /api/chat { question, session_id }
4. Go Handler 解析请求
5. Service.getOrCreateSession(session_id) 获取/创建会话
6. Service 将用户消息追加到 History
7. Service 调用 Retriever.Query(question) → 返回 Top-3 知识片段
8. Service 组装完整 Prompt：
   System: "你是企业知识库助手，请基于以下上下文回答..."
   Context: [知识片段 1..3]
   History: [最近 10 轮对话]
   User: question
9. Service 调用 LLM Client.StreamChat(ctx, messages) → 返回 token channel
10. LLM Client 构造 HTTP 请求 POST https://api.deepseek.com/chat/completions
    设置 stream: true
11. DeepSeek API 返回 streaming response，逐行解析 data: {...}
12. 每收到一个 token，写入 channel
13. Handler 从 channel 读到 token，写 SSE event 到 ResponseWriter + Flush()
14. Frontend (fetch Reader) 读到 SSE event，解析 token，追加到助理消息
15. Vue 响应式更新 DOM，marked 渲染 Markdown
16. 用户看到文字逐字出现（打字机效果）
17. 收到 done 事件，Service 将完整回复追加到 History，关闭 channel
18. 前端 isStreaming = false，输入框恢复可用
```

---

## 6. Error Handling & Edge Cases

| 场景 | 处理方式 |
|---|---|
| **DeepSeek API 超时** | Service 层设置 30s 超时，超时后发送 error 事件，消息体显示"服务超时，请重试" |
| **DeepSeek API 返回 HTTP 错误** | 读取响应状态码非 200，发送 error 事件，显示具体错误 |
| **网络中断** | fetch 的 reader.read() 抛出异常，catch 后设置 isStreaming=false，已有内容保留 |
| **RAG 返回 0 结果** | 仍调用 LLM，仅用历史 + 用户问题（无上下文），不阻断流程 |
| **客户端断开** | `request.Context().Done()` 触发，停止 LLM 调用，释放资源 |
| **用户快速连续发送** | 不做防抖/限流，但保持 isStreaming 状态以禁用输入框（前端控制） |
| **Markdown 解析异常** | marked.parse 失败时回退为纯文本展示 |

---

## 7. Configuration & Environment

**Backend (.env):**
```
DEEPSEEK_API_KEY=sk-xxxx
DEEPSEEK_BASE_URL=https://api.deepseek.com
LISTEN_ADDR=:8080
ALLOWED_ORIGIN=http://localhost:5173
```

**Frontend (vite.config.ts):**
```ts
export default defineConfig({
  server: { proxy: { '/api': 'http://localhost:8080' } }
})
```

> 开发时通过 Vite proxy 避免跨域问题；生产部署时反向代理（nginx）或将前端静态文件与后端同域部署。

---

## 8. Constraints & Out of Scope

- **不实现** 会话持久化（重启后会话丢失）
- **不实现** 多会话切换/历史列表
- **不实现** 用户认证/权限
- **不实现** 文件上传/附件
- **不实现** 后端生产 HTTPS/优雅关闭/日志分级

---

## 9. Verification Criteria

验收时可验证的场景：

1. ✅ 发送问题 → 看到流式打字机效果（字逐个出现）
2. ✅ 回答包含 Markdown 格式（代码块高亮、标题、列表等）
3. ✅ 多轮对话中记住前文（如第一问"公司年假政策"，第二问"具体怎么申请"）
4. ✅ 问题涉及知识库内容 → 回答引用了相关上下文
5. ✅ 断开网络 → 错误提示，已有内容保留
6. ✅ API Key 错误 → error 事件在前端展示
