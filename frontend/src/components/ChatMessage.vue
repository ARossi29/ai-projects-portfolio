<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import { markedHighlight } from 'marked-highlight'
import hljs from 'highlight.js'
import 'highlight.js/styles/github.css'

marked.use(markedHighlight({
  langPrefix: 'hljs language-',
  highlight(code: string, lang: string) {
    const language = hljs.getLanguage(lang) ? lang : 'plaintext'
    return hljs.highlight(code, { language }).value
  },
}))

const props = defineProps<{
  content: string
  role: 'user' | 'assistant'
}>()

const renderedHTML = computed(() => {
  if (!props.content) return ''
  return marked.parse(props.content, { async: false }) as string
})
</script>

<template>
  <div :class="['message', role]">
    <div class="avatar">
      {{ role === 'user' ? 'U' : 'AI' }}
    </div>
    <div class="bubble">
      <div v-if="role === 'user'" class="text-plain">{{ content }}</div>
      <div v-else class="text-markdown" v-html="renderedHTML"></div>
    </div>
  </div>
</template>

<style scoped>
.message {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  max-width: var(--max-width);
  margin-left: auto;
  margin-right: auto;
  width: 100%;
  padding: 0 16px;
}

.message.user {
  flex-direction: row-reverse;
}

.avatar {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 13px;
  font-weight: 700;
  flex-shrink: 0;
}

.message.user .avatar {
  background: var(--color-primary);
  color: white;
}

.message.assistant .avatar {
  background: #10b981;
  color: white;
}

.bubble {
  max-width: 75%;
  padding: 12px 16px;
  border-radius: var(--radius);
  line-height: 1.6;
  font-size: 15px;
}

.message.user .bubble {
  background: var(--color-user-bg);
  border-bottom-right-radius: 4px;
}

.message.assistant .bubble {
  background: var(--color-assistant-bg);
  border: 1px solid var(--color-border);
  border-bottom-left-radius: 4px;
}

.text-markdown :deep(pre) {
  background: #1e293b;
  color: #e2e8f0;
  padding: 16px;
  border-radius: 8px;
  overflow-x: auto;
  margin: 8px 0;
  font-size: 14px;
}

.text-markdown :deep(code) {
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 14px;
}

.text-markdown :deep(p code) {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  color: #e11d48;
}

.text-markdown :deep(pre code) {
  background: none;
  padding: 0;
  color: inherit;
}

.text-markdown :deep(h1), .text-markdown :deep(h2), .text-markdown :deep(h3) {
  margin: 16px 0 8px;
}

.text-markdown :deep(p) {
  margin: 8px 0;
}

.text-markdown :deep(ul), .text-markdown :deep(ol) {
  padding-left: 24px;
  margin: 8px 0;
}

.text-markdown :deep(blockquote) {
  border-left: 4px solid var(--color-primary);
  padding-left: 12px;
  color: var(--color-text-secondary);
  margin: 8px 0;
}

.text-markdown :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 8px 0;
}

.text-markdown :deep(th), .text-markdown :deep(td) {
  border: 1px solid var(--color-border);
  padding: 8px 12px;
  text-align: left;
}

.text-markdown :deep(th) {
  background: #f1f5f9;
  font-weight: 600;
}
</style>
