<template>
  <view class="page-detail">
    <view class="detail-card" v-if="card">
      <view class="detail-header">
        <view :class="['type-badge', card.card_type]">
          {{ typeLabel }}
        </view>
        <view class="header-actions">
          <text class="action-btn" @click="startEdit">编辑</text>
          <text class="action-btn delete" @click="confirmDelete">删除</text>
        </view>
      </view>

      <text class="detail-title">{{ card.title }}</text>

      <text class="detail-text" v-if="card.detail">{{ card.detail }}</text>

      <view class="detail-tags" v-if="card.tags && card.tags.length">
        <text class="tag" v-for="(tag, idx) in card.tags" :key="idx">{{ tag }}</text>
      </view>

      <view class="detail-raw">
        <text class="raw-label">原始语音文字</text>
        <text class="raw-text">{{ card.raw_text }}</text>
      </view>

      <view class="detail-meta">
        <text>录音时长: {{ card.duration_sec }}秒</text>
        <text>创建时间: {{ formatTime(card.created_at) }}</text>
      </view>
    </view>

    <!-- Edit modal -->
    <view class="modal-overlay" v-if="editing" @click="cancelEdit">
      <view class="modal-content" @click.stop>
        <text class="modal-title">编辑卡片</text>

        <view class="form-group">
          <text class="form-label">类型</text>
          <picker :value="editTypeIndex" :range="typeOptions" @change="onTypeChange">
            <text class="picker-value">{{ typeOptions[editTypeIndex] }}</text>
          </picker>
        </view>

        <view class="form-group">
          <text class="form-label">标题</text>
          <input class="form-input" v-model="editTitle" placeholder="输入标题" />
        </view>

        <view class="form-group">
          <text class="form-label">详情</text>
          <textarea class="form-textarea" v-model="editDetail" placeholder="输入详情" />
        </view>

        <view class="form-group">
          <text class="form-label">标签（逗号分隔）</text>
          <input class="form-input" v-model="editTagsStr" placeholder="标签1,标签2" />
        </view>

        <view class="modal-actions">
          <text class="modal-btn cancel" @click="cancelEdit">取消</text>
          <text class="modal-btn save" @click="saveEdit">保存</text>
        </view>
      </view>
    </view>
  </view>
</template>

<script>
import { api } from '../../utils/api'

export default {
  data() {
    return {
      card: null,
      editing: false,
      editTitle: '',
      editDetail: '',
      editTypeIndex: 0,
      editTagsStr: '',
      typeOptions: ['todo', 'idea', 'note']
    }
  },

  computed: {
    typeLabel() {
      const labels = { todo: '待办', idea: '灵感', note: '笔记' }
      return labels[this.card?.card_type] || '笔记'
    }
  },

  onLoad(options) {
    if (options.id) {
      this.loadCard(options.id)
    }
  },

  methods: {
    async loadCard(id) {
      try {
        const result = await api.getCard(id)
        this.card = result.data
      } catch (err) {
        uni.showToast({ title: '加载失败', icon: 'none' })
      }
    },

    formatTime(isoStr) {
      if (!isoStr) return ''
      const d = new Date(isoStr)
      return d.toLocaleString('zh-CN')
    },

    startEdit() {
      if (!this.card) return
      this.editTitle = this.card.title
      this.editDetail = this.card.detail
      this.editTypeIndex = this.typeOptions.indexOf(this.card.card_type)
      if (this.editTypeIndex < 0) this.editTypeIndex = 2
      this.editTagsStr = (this.card.tags || []).join(', ')
      this.editing = true
    },

    cancelEdit() {
      this.editing = false
    },

    onTypeChange(e) {
      this.editTypeIndex = e.detail.value
    },

    async saveEdit() {
      try {
        const tags = this.editTagsStr
          .split(',')
          .map(t => t.trim())
          .filter(Boolean)

        const result = await api.updateCard(this.card.id, {
          card_type: this.typeOptions[this.editTypeIndex],
          title: this.editTitle,
          detail: this.editDetail,
          tags
        })

        this.card = result.data
        this.editing = false
        uni.showToast({ title: '保存成功', icon: 'success' })
      } catch (err) {
        uni.showToast({ title: '保存失败', icon: 'none' })
      }
    },

    confirmDelete() {
      uni.showModal({
        title: '确认删除',
        content: '确定要删除这张卡片吗？',
        success: async (res) => {
          if (res.confirm) {
            try {
              await api.deleteCard(this.card.id)
              uni.showToast({ title: '已删除', icon: 'success' })
              setTimeout(() => uni.navigateBack(), 1000)
            } catch (err) {
              uni.showToast({ title: '删除失败', icon: 'none' })
            }
          }
        }
      })
    }
  }
}
</script>

<style scoped>
.page-detail {
  min-height: 100vh;
  padding: 30rpx;
  background: #f5f6fa;
}

.detail-card {
  background: #fff;
  border-radius: 20rpx;
  padding: 32rpx;
  box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06);
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24rpx;
}

.type-badge {
  padding: 8rpx 20rpx;
  border-radius: 8rpx;
  font-size: 24rpx;
  font-weight: 600;
  color: #fff;
}

.type-badge.todo { background: #6c63ff; }
.type-badge.idea { background: #f39c12; }
.type-badge.note { background: #95a5a6; }

.header-actions {
  display: flex;
  gap: 16rpx;
}

.action-btn {
  font-size: 26rpx;
  color: #6c63ff;
  padding: 8rpx 16rpx;
}

.action-btn.delete { color: #ff4757; }

.detail-title {
  font-size: 40rpx;
  font-weight: 700;
  color: #2d2d2d;
  display: block;
  line-height: 1.4;
}

.detail-text {
  font-size: 30rpx;
  color: #555;
  margin-top: 16rpx;
  display: block;
  line-height: 1.6;
}

.detail-tags {
  display: flex;
  gap: 12rpx;
  margin-top: 20rpx;
  flex-wrap: wrap;
}

.tag {
  font-size: 22rpx;
  color: #6c63ff;
  background: #f0eeff;
  padding: 4rpx 16rpx;
  border-radius: 8rpx;
}

.detail-raw {
  margin-top: 32rpx;
  padding: 20rpx;
  background: #f8f8f8;
  border-radius: 12rpx;
}

.raw-label {
  font-size: 24rpx;
  color: #999;
  display: block;
  margin-bottom: 8rpx;
}

.raw-text {
  font-size: 26rpx;
  color: #666;
  line-height: 1.5;
}

.detail-meta {
  margin-top: 24rpx;
  display: flex;
  gap: 24rpx;
  font-size: 22rpx;
  color: #aaa;
}

/* Edit Modal */
.modal-overlay {
  position: fixed;
  top: 0; left: 0; right: 0; bottom: 0;
  background: rgba(0,0,0,0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 100;
}

.modal-content {
  background: #fff;
  border-radius: 20rpx;
  padding: 40rpx;
  width: 80%;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-title {
  font-size: 36rpx;
  font-weight: 700;
  margin-bottom: 30rpx;
  display: block;
}

.form-group { margin-bottom: 24rpx; }
.form-label {
  font-size: 26rpx;
  color: #666;
  display: block;
  margin-bottom: 8rpx;
}

.form-input {
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
  width: 100%;
  box-sizing: border-box;
}

.form-textarea {
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
  width: 100%;
  height: 160rpx;
  box-sizing: border-box;
}

.picker-value {
  display: block;
  border: 2rpx solid #e0e0e0;
  border-radius: 10rpx;
  padding: 16rpx 20rpx;
  font-size: 28rpx;
}

.modal-actions {
  display: flex;
  gap: 20rpx;
  margin-top: 32rpx;
}

.modal-btn {
  flex: 1;
  text-align: center;
  padding: 20rpx;
  border-radius: 12rpx;
  font-size: 30rpx;
  font-weight: 600;
}

.modal-btn.cancel {
  background: #f0f0f0;
  color: #666;
}

.modal-btn.save {
  background: #6c63ff;
  color: #fff;
}
</style>
