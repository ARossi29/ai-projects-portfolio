<template>
  <view class="card-item" @click="$emit('click', card)">
    <view class="card-type-badge" :class="card.card_type">
      <text>{{ typeLabel }}</text>
    </view>

    <view class="card-content">
      <text class="card-title">{{ card.title }}</text>
      <text class="card-detail" v-if="card.detail">{{ card.detail }}</text>

      <view class="card-meta">
        <text class="card-time">{{ formatTime(card.created_at) }}</text>
        <view class="card-tags" v-if="card.tags && card.tags.length">
          <text class="tag" v-for="(tag, idx) in card.tags" :key="idx">{{ tag }}</text>
        </view>
      </view>
    </view>

    <text class="card-arrow">›</text>
  </view>
</template>

<script>
export default {
  props: {
    card: {
      type: Object,
      required: true
    }
  },

  emits: ['click'],

  computed: {
    typeLabel() {
      const labels = { todo: '待办', idea: '灵感', note: '笔记' }
      return labels[this.card.card_type] || '笔记'
    }
  },

  methods: {
    formatTime(isoStr) {
      if (!isoStr) return ''
      const d = new Date(isoStr)
      const month = String(d.getMonth() + 1).padStart(2, '0')
      const day = String(d.getDate()).padStart(2, '0')
      const hour = String(d.getHours()).padStart(2, '0')
      const min = String(d.getMinutes()).padStart(2, '0')
      return `${month}-${day} ${hour}:${min}`
    }
  }
}
</script>

<style scoped>
.card-item {
  display: flex;
  align-items: center;
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx 28rpx;
  margin: 12rpx 0;
  box-shadow: 0 2rpx 12rpx rgba(0, 0, 0, 0.06);
  transition: transform 0.15s;
}

.card-item:active {
  transform: scale(0.98);
}

.card-type-badge {
  padding: 8rpx 16rpx;
  border-radius: 8rpx;
  font-size: 20rpx;
  font-weight: 600;
  color: #fff;
  margin-right: 20rpx;
  flex-shrink: 0;
}

.card-type-badge.todo { background: #6c63ff; }
.card-type-badge.idea { background: #f39c12; }
.card-type-badge.note { background: #95a5a6; }

.card-content {
  flex: 1;
  min-width: 0;
}

.card-title {
  font-size: 30rpx;
  font-weight: 600;
  color: #2d2d2d;
  display: block;
  line-height: 1.4;
}

.card-detail {
  font-size: 26rpx;
  color: #666;
  margin-top: 8rpx;
  display: block;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-meta {
  display: flex;
  align-items: center;
  margin-top: 12rpx;
  gap: 12rpx;
}

.card-time {
  font-size: 22rpx;
  color: #aaa;
}

.card-tags {
  display: flex;
  gap: 8rpx;
  flex-wrap: wrap;
}

.tag {
  font-size: 20rpx;
  color: #6c63ff;
  background: #f0eeff;
  padding: 2rpx 12rpx;
  border-radius: 6rpx;
}

.card-arrow {
  font-size: 36rpx;
  color: #ccc;
  margin-left: 12rpx;
  flex-shrink: 0;
}
</style>
