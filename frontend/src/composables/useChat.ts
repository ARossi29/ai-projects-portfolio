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
  let currentAssistant: Message | null = null

  function startSmoothing(msg: Message) {
    currentAssistant = msg
    timerId = setInterval(() => {
      if (charQueue.length === 0) return
      const char = charQueue.shift()!
      currentAssistant!.content += char
    }, TYPING_INTERVAL_MS)
  }

  function stopSmoothing(flush: boolean) {
    if (timerId !== null) {
      clearInterval(timerId)
      timerId = null
    }
    if (flush && currentAssistant !== null && charQueue.length > 0) {
      currentAssistant.content += charQueue.join('')
      charQueue.length = 0
    }
    currentAssistant = null
  }

  function cleanup() {
    stopSmoothing(false)
  }

  // Safety: clean up timer if composable host unmounts mid-stream
  onUnmounted(cleanup)
  // ---- end smoothing queue ----

  async function send(question: string) {
    messages.value.push({ role: 'user', content: question })

    const assistantMsg: Message = { role: 'assistant', content: '' }
    messages.value.push(assistantMsg)
    isStreaming.value = true

    // Start the smoothing timer — characters will appear one-by-one
    startSmoothing(assistantMsg)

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
        assistantMsg.content = `**错误：** ${errData.error || response.statusText}`
        isStreaming.value = false
        return
      }

      const reader = response.body!.getReader()
      const decoder = new TextDecoder()
      let buffer = ''

      while (true) {
        const { done, value } = await reader.read()
        if (done) break

        buffer += decoder.decode(value, { stream: true })
        const parts = buffer.split('\n\n')
        buffer = parts.pop() || ''

        for (const part of parts) {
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
              // Push each character into the smoothing queue
              for (const char of token) {
                charQueue.push(char)
              }
            } catch {
              // skip malformed JSON
            }
          } else if (eventType === 'done') {
            stopSmoothing(true)
            isStreaming.value = false
          } else if (eventType === 'error' && dataLine) {
            stopSmoothing(true)
            try {
              const { error } = JSON.parse(dataLine)
              assistantMsg.content = `**错误：** ${error}`
            } catch {
              assistantMsg.content = '**错误：** 服务器返回异常'
            }
            isStreaming.value = false
          }
        }
      }
    } catch (err) {
      stopSmoothing(true)
      assistantMsg.content = `**网络错误：** ${err instanceof Error ? err.message : '连接失败，请检查网络'}`
    } finally {
      isStreaming.value = false
    }
  }

  function newSession() {
    stopSmoothing(false) // discard any queued chars
    sessionId.value = crypto.randomUUID()
    messages.value = []
  }

  return { messages, isStreaming, send, newSession }
}
