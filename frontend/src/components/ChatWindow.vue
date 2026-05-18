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
  { flush: 'post' },
)
</script>

<template>
  <div class="window">
    <!-- Minimal header -->
    <header class="header">
      <div class="header-left">
        <span class="logo">✦</span>
        <span class="title">AI 知识库</span>
      </div>
      <button
        class="new-btn"
        :disabled="isStreaming"
        @click="emit('newSession')"
      >
        + 新对话
      </button>
    </header>

    <!-- Empty state -->
    <div v-if="messages.length === 0" class="empty">
      <div class="empty-icon">✦</div>
      <h2 class="empty-title">有什么可以帮助你的？</h2>
      <p class="empty-desc">你可以询问公司制度、流程规范等方面的问题</p>
    </div>

    <!-- Message list -->
    <div v-else class="messages">
      <ChatMessage
        v-for="(msg, i) in messages"
        :key="i"
        :content="msg.content"
        :role="msg.role as 'user' | 'assistant'"
        :is-last="i === messages.length - 1"
        :is-streaming="isStreaming"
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
  min-height: 0;
  background: var(--color-surface);
}

/* ---- header ---- */
.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 14px 24px;
  border-bottom: 1px solid var(--color-border-light);
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.logo {
  font-size: 18px;
  color: var(--color-primary);
}

.title {
  font-size: 16px;
  font-weight: 600;
  letter-spacing: -0.01em;
}

.new-btn {
  padding: 6px 14px;
  border: 1px solid var(--color-border);
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  color: var(--color-text-secondary);
  transition: all 0.15s;
}

.new-btn:hover:not(:disabled) {
  background: var(--color-bg);
  color: var(--color-text);
  border-color: #d0d0d0;
}

.new-btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

/* ---- messages ---- */
.messages {
  flex: 1;
  overflow-y: auto;
  padding: 28px 0 24px;
}

/* ---- empty state ---- */
.empty {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 0 24px;
  text-align: center;
}

.empty-icon {
  font-size: 40px;
  margin-bottom: 16px;
  color: #d0d0d0;
}

.empty-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--color-text);
  margin-bottom: 8px;
}

.empty-desc {
  font-size: 14px;
  color: var(--color-text-secondary);
  max-width: 320px;
}
</style>
