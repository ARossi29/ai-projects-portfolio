<template>
  <view class="page-index">
    <!-- Header -->
    <view class="header">
      <text class="app-title">AI 灵感捕手</text>
      <text class="app-subtitle">按住说话 · AI 提炼</text>
    </view>

    <!-- Record Button -->
    <record-button
      ref="recordBtn"
      :disabled="loading"
      @record-start="onRecordStart"
      @record-stop="onRecordStop"
    />

    <!-- Result toast / error -->
    <view class="result-toast" v-if="resultMessage">
      <text :class="['toast-text', resultType]">{{ resultMessage }}</text>
    </view>

    <!-- Card List -->
    <view class="section-header">
      <text class="section-title">历史记录</text>
      <view class="filter-tabs">
        <text
          v-for="tab in filterTabs"
          :key="tab.value"
          :class="['filter-tab', { active: activeFilter === tab.value }]"
          @click="switchFilter(tab.value)"
        >{{ tab.label }}</text>
      </view>
    </view>

    <view class="card-list" v-if="cards.length > 0">
      <card-item
        v-for="card in cards"
        :key="card.id"
        :card="card"
        @click="goDetail"
      />
    </view>

    <view class="empty-state" v-else-if="!loading">
      <text class="empty-icon">🎙️</text>
      <text class="empty-text">还没有记录</text>
      <text class="empty-hint">按住下方按钮开始第一次录音</text>
    </view>

    <view class="loading-more" v-if="loading && cards.length > 0">
      <text>加载中...</text>
    </view>
  </view>
</template>

<script>
import { recorderManager } from '../../utils/recorder'
import { api } from '../../utils/api'

export default {
  data() {
    return {
      cards: [],
      loading: false,
      activeFilter: '',
      resultMessage: '',
      resultType: 'success',
      page: 1,
      hasMore: true,
      filterTabs: [
        { label: '全部', value: '' },
        { label: '待办', value: 'todo' },
        { label: '灵感', value: 'idea' },
        { label: '笔记', value: 'note' }
      ]
    }
  },

  onLoad() {
    this.loadCards(true)
    this.setupRecorder()
  },

  methods: {
    setupRecorder() {
      recorderManager.on('onStop', (res) => {
        this.uploadAndTranscribe(res.tempFilePath, res.duration)
      })

      recorderManager.on('onError', (err) => {
        this.showResult(err.message, 'error')
        this.$refs.recordBtn?.setState('idle')
      })

      recorderManager.on('onDuration', (sec) => {
        this.$refs.recordBtn?.setDuration(sec)
      })
    },

    onRecordStart() {
      recorderManager.start()
    },

    onRecordStop() {
      recorderManager.stop()
      this.$refs.recordBtn?.setState('uploading')
    },

    async uploadAndTranscribe(tempFilePath, duration) {
      this.loading = true
      this.$refs.recordBtn?.setState('processing')

      try {
        const data = await api.transcribe(tempFilePath, duration)
        this.showResult('AI 提炼完成！', 'success')
        this.$refs.recordBtn?.setState('idle')
        this.loadCards(true)
      } catch (err) {
        this.showResult(err.message || '处理失败，请重试', 'error')
        this.$refs.recordBtn?.setState('idle')
      } finally {
        this.loading = false
      }
    },

    async loadCards(reset = false) {
      if (reset) {
        this.page = 1
        this.hasMore = true
      }
      if (!this.hasMore) return

      this.loading = true
      try {
        const result = await api.listCards(this.page, 20, this.activeFilter)
        const items = result.data?.items || []
        if (reset) {
          this.cards = items
        } else {
          this.cards = this.cards.concat(items)
        }
        this.hasMore = items.length === 20
        this.page++
      } catch (err) {
        console.error('Load cards failed:', err)
      } finally {
        this.loading = false
      }
    },

    switchFilter(type) {
      if (this.activeFilter === type) return
      this.activeFilter = type
      this.loadCards(true)
    },

    goDetail(card) {
      uni.navigateTo({
        url: `/pages/detail/detail?id=${card.id}`
      })
    },

    showResult(msg, type) {
      this.resultMessage = msg
      this.resultType = type
      setTimeout(() => {
        this.resultMessage = ''
      }, 3000)
    }
  }
}
</script>

<style scoped>
.page-index {
  min-height: 100vh;
  padding: 0 30rpx 40rpx;
  background: linear-gradient(180deg, #1a1a2e 0%, #f5f6fa 300rpx);
}

.header {
  text-align: center;
  padding-top: 60rpx;
  padding-bottom: 20rpx;
}

.app-title {
  font-size: 48rpx;
  font-weight: 700;
  color: #fff;
}

.app-subtitle {
  font-size: 26rpx;
  color: rgba(255, 255, 255, 0.6);
  margin-top: 8rpx;
}

.result-toast {
  text-align: center;
  margin: 16rpx 0;
}

.toast-text {
  font-size: 28rpx;
  padding: 12rpx 32rpx;
  border-radius: 40rpx;
  display: inline-block;
}

.toast-text.success {
  background: #e8f5e9;
  color: #2e7d32;
}

.toast-text.error {
  background: #fce4ec;
  color: #c62828;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 30rpx 0 16rpx;
}

.section-title {
  font-size: 34rpx;
  font-weight: 700;
  color: #2d2d2d;
}

.filter-tabs {
  display: flex;
  gap: 12rpx;
}

.filter-tab {
  font-size: 24rpx;
  color: #888;
  padding: 4rpx 16rpx;
  border-radius: 20rpx;
  background: #f0f0f0;
}

.filter-tab.active {
  color: #fff;
  background: #6c63ff;
}

.card-list {
  padding-bottom: 40rpx;
}

.empty-state {
  text-align: center;
  padding: 100rpx 0;
}

.empty-icon {
  font-size: 80rpx;
}

.empty-text {
  font-size: 32rpx;
  color: #888;
  margin-top: 20rpx;
  display: block;
}

.empty-hint {
  font-size: 26rpx;
  color: #bbb;
  margin-top: 8rpx;
}

.loading-more {
  text-align: center;
  padding: 20rpx;
  color: #888;
  font-size: 26rpx;
}
</style>
