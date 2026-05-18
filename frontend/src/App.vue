<script setup lang="ts">
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat'

const { messages, isStreaming, send, newSession } = useChat()
</script>

<template>
  <ChatWindow
    :messages="messages"
    :is-streaming="isStreaming"
    @new-session="newSession"
  />
  <ChatInput
    :disabled="isStreaming"
    @send="send"
  />
</template>
