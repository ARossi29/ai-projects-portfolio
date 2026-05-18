<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import { markedHighlight } from 'marked-highlight'
import hljs from 'highlight.js'
import 'highlight.js/styles/night-owl.css'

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
  isLast: boolean
  isStreaming: boolean
}>()

const renderedHTML = computed(() => {
  if (!props.content) return ''
  return marked.parse(props.content, { async: false }) as string
})
</script>

<template>
  <div :class="['message', role]">
    <!-- AI avatar: left side, only for assistant -->
    <div v-if="role === 'assistant'" class="avatar">
      <span class="avatar-icon">✨</span>
    </div>

    <!-- Spacer for user messages (pushes bubble right) -->
    <div v-if="role === 'user'" class="spacer" />

    <div :class="['bubble', role]">
      <div v-if="role === 'user'" class="text-user">{{ content }}</div>
      <div v-else class="text-markdown" v-html="renderedHTML"></div>

      <!-- Blinking cursor when streaming the last assistant message -->
      <span v-if="isLast && isStreaming && role === 'assistant'" class="cursor">▍</span>
    </div>
  </div>
</template>

<style scoped>
.message {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
  max-width: var(--max-width);
  margin-left: auto;
  margin-right: auto;
  width: 100%;
  padding: 0 24px;
}

/* ---- user (right-aligned pill) ---- */
.message.user {
  justify-content: flex-end;
}

.spacer {
  flex: 1;
}

.bubble.user {
  background: var(--color-user-bg);
  color: var(--color-user-text);
  border-radius: 20px;
  border-bottom-right-radius: 6px;
  padding: 10px 18px;
  max-width: 70%;
}

.text-user {
  font-size: 15px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-word;
}

/* ---- assistant (left-aligned, no bubble) ---- */
.avatar {
  flex-shrink: 0;
  width: 28px;
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 2px;
}

.avatar-icon {
  font-size: 18px;
  line-height: 1;
}

.bubble.assistant {
  flex: 1;
  min-width: 0;
}

/* ---- markdown body ---- */
.text-markdown {
  font-size: 15px;
  line-height: 1.75;
  color: var(--color-text);
  word-break: break-word;
}

.text-markdown :deep(p) {
  margin: 8px 0;
}
.text-markdown :deep(p:first-child) {
  margin-top: 0;
}

.text-markdown :deep(h1),
.text-markdown :deep(h2),
.text-markdown :deep(h3),
.text-markdown :deep(h4) {
  margin: 20px 0 10px;
  font-weight: 600;
  line-height: 1.4;
}
.text-markdown :deep(h1) { font-size: 20px; }
.text-markdown :deep(h2) { font-size: 18px; }
.text-markdown :deep(h3) { font-size: 16px; }

.text-markdown :deep(ul),
.text-markdown :deep(ol) {
  padding-left: 24px;
  margin: 8px 0;
}
.text-markdown :deep(li) {
  margin: 4px 0;
}

.text-markdown :deep(blockquote) {
  border-left: 3px solid #d0d0d0;
  padding-left: 14px;
  color: var(--color-text-secondary);
  margin: 12px 0;
}

.text-markdown :deep(hr) {
  border: none;
  border-top: 1px solid var(--color-border);
  margin: 16px 0;
}

.text-markdown :deep(a) {
  color: var(--color-primary);
  text-decoration: none;
}
.text-markdown :deep(a:hover) {
  text-decoration: underline;
}

.text-markdown :deep(strong) {
  font-weight: 600;
}

/* ---- inline code ---- */
.text-markdown :deep(p code),
.text-markdown :deep(li code) {
  font-family: var(--font-mono);
  font-size: 13px;
  background: #f0f0f0;
  padding: 2px 7px;
  border-radius: 5px;
  color: #e11d48;
}

/* ---- code blocks ---- */
.text-markdown :deep(pre) {
  background: var(--color-code-bg);
  color: var(--color-code-text);
  padding: 16px 20px;
  border-radius: 12px;
  overflow-x: auto;
  margin: 12px 0;
  font-size: 13px;
  line-height: 1.6;
}

.text-markdown :deep(pre code) {
  font-family: var(--font-mono);
  background: none;
  padding: 0;
  color: inherit;
  font-size: inherit;
}

/* ---- tables ---- */
.text-markdown :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 12px 0;
  font-size: 14px;
}
.text-markdown :deep(th),
.text-markdown :deep(td) {
  border: 1px solid var(--color-border);
  padding: 8px 14px;
  text-align: left;
}
.text-markdown :deep(th) {
  background: #f5f5f5;
  font-weight: 600;
}

/* ---- images ---- */
.text-markdown :deep(img) {
  max-width: 100%;
  border-radius: 8px;
  margin: 8px 0;
}

/* ---- cursor ---- */
.cursor {
  display: inline-block;
  font-size: 15px;
  color: var(--color-primary);
  animation: blink 1s step-end infinite;
  line-height: 1;
}

@keyframes blink {
  50% { opacity: 0; }
}
</style>
