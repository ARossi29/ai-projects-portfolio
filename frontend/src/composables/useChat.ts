import { ref } from 'vue'
import type { Message } from '../types'

export function useChat() {
  const messages = ref<Message[]>([])
  const sessionId = ref(crypto.randomUUID())
  const isStreaming = ref(false)

  async function send(question: string) {
    messages.value.push({ role: 'user', content: question })

    const assistantMsg: Message = { role: 'assistant', content: '' }
    messages.value.push(assistantMsg)
    isStreaming.value = true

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
              assistantMsg.content += token
            } catch {
              // skip malformed JSON
            }
          } else if (eventType === 'done') {
            isStreaming.value = false
          } else if (eventType === 'error' && dataLine) {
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
      assistantMsg.content = `**网络错误：** ${err instanceof Error ? err.message : '连接失败，请检查网络'}`
    } finally {
      isStreaming.value = false
    }
  }

  function newSession() {
    sessionId.value = crypto.randomUUID()
    messages.value = []
  }

  return { messages, isStreaming, send, newSession }
}
