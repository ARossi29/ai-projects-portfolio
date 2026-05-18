import { ref, onUnmounted } from 'vue'
import type { Message } from '../types'

const TYPING_INTERVAL_MS = 25

export function useChat() {
  const messages = ref<Message[]>([])
  const sessionId = ref(crypto.randomUUID())
  const isStreaming = ref(false)

  // ---- smoothing queue ----
  const charQueue: string[] = []
  let timerId: ReturnType<typeof setInterval> | null = null
  let currentIndex: number | null = null

  function startSmoothing(index: number) {
    currentIndex = index
    if (timerId !== null) return
    timerId = setInterval(() => {
      if (charQueue.length === 0 || currentIndex === null) return
      const char = charQueue.shift()!
      // ⚡ Access through reactive proxy so Vue detects the change
      messages.value[currentIndex].content += char
    }, TYPING_INTERVAL_MS)
  }

  function stopSmoothing(flush: boolean) {
    if (timerId !== null) {
      clearInterval(timerId)
      timerId = null
    }
    if (flush && currentIndex !== null && charQueue.length > 0) {
      // ⚡ Same reactive path
      messages.value[currentIndex].content += charQueue.join('')
      charQueue.length = 0
    }
    currentIndex = null
  }

  function cleanup() {
    stopSmoothing(false)
  }

  onUnmounted(cleanup)
  // ---- end smoothing queue ----

  async function send(question: string) {
    messages.value.push({ role: 'user', content: question })

    const assistantIdx = messages.value.length
    messages.value.push({ role: 'assistant', content: '' })
    isStreaming.value = true

    // Start smoothing — pass index so we always mutate through the reactive proxy
    startSmoothing(assistantIdx)

    try {
      const response = await fetch('/api/chat', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          question,
          session_id: sessionId.value,
        }),
      })

      if (!response.ok) {
        stopSmoothing(true)
        const errData = await response.json().catch(() => ({ error: '请求失败' }))
        messages.value[assistantIdx].content = `**错误：** ${errData.error || response.statusText}`
        isStreaming.value = false
        return
      }

      const reader = response.body!.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()

        // 🔴 FIX 1: Always decode even if done — value may carry final bytes
        if (value) {
          buffer += decoder.decode(value, { stream: true })
        }

        // Parse complete SSE events (separated by \n\n)
        const parts = buffer.split('\n\n')
        // Keep the last (potentially incomplete) segment as the new buffer
        buffer = parts.pop() || ''

        for (const part of parts) {
          if (!part.trim()) continue
          handleSSEEvent(part, assistantIdx)
        }

        // 🔴 FIX 2: When stream ends, drain any remaining data in buffer
        if (done) {
          if (buffer.trim()) {
            handleSSEEvent(buffer, assistantIdx)
            buffer = ''
          }
          break
        }
      }
    } catch (err) {
      stopSmoothing(true)
      messages.value[assistantIdx].content =
        `**网络错误：** ${err instanceof Error ? err.message : '连接失败，请检查网络'}`
    } finally {
      isStreaming.value = false
    }
  }

  function handleSSEEvent(part: string, assistantIdx: number) {
    const lines = part.split('\n')
    let eventType = ''
    let dataLine = ''

    for (const line of lines) {
      if (line.startsWith('event:')) {
        eventType = line.slice(6).trim()
      } else if (line.startsWith('data:')) {
        dataLine = line.slice(5).trim()
      }
    }

    if (eventType === 'token' && dataLine) {
      try {
        const { token } = JSON.parse(dataLine)
        for (const char of token) {
          charQueue.push(char)
        }
      } catch {
        // skip malformed JSON
      }
    } else if (eventType === 'done') {
      stopSmoothing(true)
    } else if (eventType === 'error' && dataLine) {
      stopSmoothing(true)
      try {
        const { error } = JSON.parse(dataLine)
        messages.value[assistantIdx].content = `**错误：** ${error}`
      } catch {
        messages.value[assistantIdx].content = '**错误：** 服务器返回异常'
      }
    }
  }

  function newSession() {
    stopSmoothing(false)
    sessionId.value = crypto.randomUUID()
    messages.value = []
  }

  return { messages, isStreaming, send, newSession }
}
