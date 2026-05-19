<template>
  <view class="record-container">
    <view
      class="record-btn"
      :class="{
        recording: state === 'recording',
        uploading: state === 'uploading',
        processing: state === 'processing'
      }"
      @touchstart="onPress"
      @touchend="onRelease"
      @touchcancel="onRelease"
    >
      <view class="ripple" v-if="state === 'recording'"></view>
      <text class="btn-icon">
        {{ state === 'idle' ? '🎤' : state === 'recording' ? '⏺' : '⏳' }}
      </text>
      <text class="btn-text">{{ buttonLabel }}</text>
    </view>

    <text class="duration-hint" v-if="state === 'recording'">
      {{ formatDuration(duration) }}
    </text>
    <text class="hint-text" v-else>{{ hintText }}</text>
  </view>
</template>

<script>
export default {
  props: {
    disabled: {
      type: Boolean,
      default: false
    }
  },

  emits: ['record-start', 'record-stop'],

  data() {
    return {
      state: 'idle', // idle | recording | uploading | processing
      duration: 0
    }
  },

  computed: {
    buttonLabel() {
      const labels = {
        idle: '按住 说话',
        recording: '松开 发送',
        uploading: '上传中...',
        processing: 'AI 提炼中...'
      }
      return labels[this.state] || '按住 说话'
    },

    hintText() {
      const hints = {
        idle: '按住按钮开始录音',
        uploading: '正在上传录音...',
        processing: '正在用 AI 提炼内容...'
      }
      return hints[this.state] || '按住按钮开始录音'
    }
  },

  methods: {
    formatDuration(sec) {
      const m = Math.floor(sec / 60)
      const s = sec % 60
      return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
    },

    onPress() {
      if (this.disabled || this.state !== 'idle') return

      uni.vibrateShort({ type: 'medium' })
      this.state = 'recording'
      this.duration = 0

      // Emit start to parent (parent manages actual recording)
      this.$emit('record-start')
    },

    onRelease() {
      if (this.state !== 'recording') return
      this.$emit('record-stop')
    },

    // Called by parent to update state
    setState(newState, payload) {
      this.state = newState
      if (newState === 'idle') {
        this.duration = 0
      }
    },

    setDuration(sec) {
      this.duration = sec
    }
  }
}
</script>

<style scoped>
.record-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40rpx 0;
}

.record-btn {
  width: 180rpx;
  height: 180rpx;
  border-radius: 50%;
  background: linear-gradient(135deg, #6c63ff, #a855f7);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  box-shadow: 0 8rpx 30rpx rgba(108, 99, 255, 0.4);
  transition: all 0.2s ease;
  position: relative;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  user-select: none;
}

.record-btn:active {
  transform: scale(0.95);
}

.record-btn.recording {
  background: linear-gradient(135deg, #ff4757, #ff6b81);
  animation: pulse 1.2s ease-in-out infinite;
}

.record-btn.uploading,
.record-btn.processing {
  opacity: 0.8;
}

.btn-icon {
  font-size: 48rpx;
  line-height: 1;
}

.btn-text {
  font-size: 22rpx;
  color: #fff;
  margin-top: 8rpx;
  font-weight: 500;
}

.ripple {
  position: absolute;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  border: 4rpx solid rgba(255, 255, 255, 0.5);
  animation: ripple 1.5s ease-out infinite;
}

.duration-hint {
  font-size: 40rpx;
  font-weight: bold;
  color: #ff4757;
  margin-top: 24rpx;
  font-variant-numeric: tabular-nums;
}

.hint-text {
  font-size: 26rpx;
  color: #888;
  margin-top: 24rpx;
}

@keyframes pulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.05); }
}

@keyframes ripple {
  0% { transform: scale(1); opacity: 1; }
  100% { transform: scale(1.5); opacity: 0; }
}
</style>
