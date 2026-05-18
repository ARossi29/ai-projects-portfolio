<script setup lang="ts">
import { nextTick, watch, ref } from 'vue'
import type { Message } from '../types'
import ChatMessage from './ChatMessage.vue'

const props = defineProps<{
  messages: Message[]
  isStreaming: boolean
}>()

const emit = defineEmits<{
  newSession: []
}>()

const bottomRef = ref<HTMLDivElement | null>(null)

watch(
  () => props.messages.length,
  async () => {
    await nextTick()
    bottomRef.value?.scrollIntoView({ behavior: 'smooth' })
  },
  { flush: 'post' }
)
</script>

<template>
  <div class="window">
    <div class="header">
      <h1>AI 知识库</h1>
      <button class="new-btn" :disabled="isStreaming" @click="emit('newSession')">
        新对话
      </button>
    </div>

    <div v-if="messages.length === 0" class="empty">
      <div class="empty-icon">💡</div>
      <h2>有什么可以帮助你的？</h2>
      <p>你可以询问关于公司制度、流程规范等方面的问题</p>
    </div>

    <div v-else class="messages">
      <ChatMessage
        v-for="(msg, i) in messages"
        :key="i"
        :content="msg.content"
        :role="msg.role as 'user' | 'assistant'"
      />
      <div ref="bottomRef" />
    </div>
  </div>
</template>

<style scoped>
.window {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  border-bottom: 1px solid var(--color-border);
  background: var(--color-surface);
}

.header h1 {
  font-size: 18px;
  font-weight: 700;
}

.new-btn {
  padding: 6px 16px;
  border: 1px solid var(--color-border);
  border-radius: 6px;
  background: var(--color-surface);
  cursor: pointer;
  font-size: 14px;
  color: var(--color-text);
  transition: all 0.2s;
}

.new-btn:hover:not(:disabled) {
  background: var(--color-bg);
  border-color: var(--color-primary);
  color: var(--color-primary);
}

.new-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px 0;
}

.empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--color-text-secondary);
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty h2 {
  font-size: 20px;
  color: var(--color-text);
  margin-bottom: 8px;
}

.empty p {
  font-size: 15px;
}
</style>
