<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  disabled: boolean
}>()

const emit = defineEmits<{
  send: [question: string]
}>()

const input = ref('')

function handleSend() {
  const text = input.value.trim()
  if (!text || props.disabled) return
  emit('send', text)
  input.value = ''
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    handleSend()
  }
}

function autoResize(e: Event) {
  const target = e.target as HTMLTextAreaElement
  target.style.height = 'auto'
  target.style.height = target.scrollHeight + 'px'
}
</script>

<template>
  <div class="input-area">
    <div class="input-container">
      <div class="input-pill">
        <textarea
          v-model="input"
          :disabled="disabled"
          placeholder="输入你的问题..."
          rows="1"
          @keydown="onKeydown"
          @input="autoResize"
        />
        <button
          class="send-btn"
          :disabled="disabled || !input.trim()"
          @click="handleSend"
        >
          <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
            <path d="M22 2L11 13M22 2l-7 20-4-9-9-4 20-7z"/>
          </svg>
        </button>
      </div>
      <p v-if="disabled" class="hint">AI 正在生成回答...</p>
    </div>
  </div>
</template>

<style scoped>
.input-area {
  padding: 0 24px 24px;
  background: var(--color-surface);
}

.input-container {
  max-width: var(--max-width);
  margin: 0 auto;
}

/* ---- pill-shaped input ---- */
.input-pill {
  display: flex;
  align-items: center;
  gap: 4px;
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-pill);
  padding: 8px 8px 8px 24px;
  box-shadow:
    0 1px 3px rgba(0, 0, 0, 0.04),
    0 4px 16px rgba(0, 0, 0, 0.04);
  transition: box-shadow 0.2s, border-color 0.2s;
}

.input-pill:focus-within {
  border-color: #d0d0d0;
  box-shadow:
    0 1px 3px rgba(0, 0, 0, 0.06),
    0 8px 24px rgba(0, 0, 0, 0.06);
}

/* textarea — centered placeholder fix */
textarea {
  flex: 1;
  border: none;
  background: transparent;
  font-family: var(--font-sans);
  font-size: 15px;
  line-height: 1.5;
  padding: 8px 0;
  resize: none;
  outline: none;
  color: var(--color-text);
  max-height: 200px;
}

/* 🔴 FIX: Placeholder vertical centering
   Default textarea has padding/mismatch that pushes placeholder up.
   We use flex alignment from parent + equal top/bottom padding above.
   The placeholder inherits line-height and aligns naturally. */
textarea::placeholder {
  color: var(--color-text-tertiary);
  font-weight: 400;
  /* line-height matches textarea's line-height, so it centers vertically */
  line-height: 1.5;
}

textarea:disabled {
  opacity: 0.5;
}

/* ---- send button ---- */
.send-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  border: none;
  background: var(--color-primary);
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  transition: background 0.15s, transform 0.15s;
}

.send-btn:hover:not(:disabled) {
  background: var(--color-primary-hover);
}

.send-btn:active:not(:disabled) {
  transform: scale(0.92);
}

.send-btn:disabled {
  background: #e5e5e5;
  color: #b0b0b0;
  cursor: not-allowed;
}

/* ---- hint ---- */
.hint {
  text-align: center;
  color: var(--color-text-tertiary);
  font-size: 12px;
  margin-top: 10px;
  letter-spacing: 0.02em;
}
</style>
