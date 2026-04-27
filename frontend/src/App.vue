<template>
  <div class="app-container" :style="{ '--app-height': height + 'px' }">
    <div class="title-bar" @mousedown="startDrag">
      <span class="app-title">📋 Pasteboard</span>
      <div class="window-controls">
        <button class="control-btn minimize" @click="minimizeWindow" title="最小化">_</button>
        <button class="control-btn close" @click="closeWindow" title="关闭">✕</button>
      </div>
    </div>

    <div class="search-container">
      <input
        ref="searchInput"
        v-model="searchQuery"
        type="text"
        placeholder="搜索剪贴板历史 (Ctrl+Alt+V 呼出)..."
        class="search-input"
        @input="handleSearch"
        @keydown="handleKeyDown"
      />
      <button v-if="searchQuery" class="clear-btn" @click="clearSearch">✕</button>
    </div>

    <div class="history-container">
      <div
        v-if="historyItems.length === 0"
        class="empty-state"
      >
        <div class="empty-icon">📭</div>
        <p>暂无剪贴板历史</p>
        <p class="empty-hint">复制一些文本后，它们会显示在这里</p>
      </div>
      <div v-else class="history-list">
        <div
          v-for="(item, index) in historyItems"
          :key="item.id"
          class="history-item"
          :class="{ active: selectedIndex === index }"
          @click="copyToClipboard(item.id)"
          @mouseenter="selectedIndex = index"
        >
          <div class="item-preview">{{ truncateText(item.content, 80) }}</div>
          <div class="item-meta">
            <span class="item-time">{{ formatTime(item.timestamp) }}</span>
            <button
              class="delete-btn"
              @click.stop="deleteItem(item.id)"
              title="删除"
            >
              🗑️
            </button>
          </div>
        </div>
      </div>
    </div>

    <div class="status-bar">
      <span class="status-text">共 {{ totalItems }} 条记录</span>
      <button v-if="totalItems > 0" class="clear-all-btn" @click="clearAllHistory">
        清空全部
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed, watch } from 'vue'

const searchQuery = ref('')
const historyItems = ref([])
const totalItems = ref(0)
const selectedIndex = ref(0)
const searchInput = ref(null)
const height = ref(500)

// 模拟Wails runtime对象（开发环境）
const runtime = {
  EventsOn: (event, callback) => {
    console.log(`[Mock] EventsOn: ${event}`)
    return () => {}
  },
  EventsOff: (event) => {
    console.log(`[Mock] EventsOff: ${event}`)
  }
}

// 模拟后端API
const mockHistory = [
  { id: '1', content: '这是第一条测试文本内容，用来测试剪贴板历史功能是否正常工作。', timestamp: Date.now() / 1000 - 60 },
  { id: '2', content: '你好，世界！Hello World!', timestamp: Date.now() / 1000 - 300 },
  { id: '3', content: '这是一段较长的文本，用于测试显示效果，看看是否能够正确换行和截断。', timestamp: Date.now() / 1000 - 600 },
  { id: '4', content: 'Vue3 + Go + Wails', timestamp: Date.now() / 1000 - 1800 },
  { id: '5', content: 'npm install', timestamp: Date.now() / 1000 - 3600 }
]

const loadHistory = async () => {
  // 实际项目中使用: const items = await window.go.main.App.GetHistory()
  // 这里使用模拟数据
  historyItems.value = [...mockHistory]
  totalItems.value = historyItems.value.length
}

const handleSearch = async () => {
  if (searchQuery.value.trim() === '') {
    await loadHistory()
  } else {
    // 实际项目中使用: const items = await window.go.main.App.SearchHistory(searchQuery.value)
    const query = searchQuery.value.toLowerCase()
    historyItems.value = mockHistory.filter(item => 
      item.content.toLowerCase().includes(query)
    )
  }
  selectedIndex.value = 0
}

const copyToClipboard = async (id) => {
  try {
    // 实际项目中使用: await window.go.main.App.CopyToClipboard(id)
    const item = historyItems.value.find(i => i.id === id)
    if (item) {
      await navigator.clipboard.writeText(item.content)
      console.log('已复制到剪贴板:', item.content.substring(0, 20) + '...')
      // 实际项目中使用: await window.go.main.App.HideWindow()
    }
  } catch (error) {
    console.error('复制失败:', error)
  }
}

const deleteItem = async (id) => {
  try {
    // 实际项目中使用: await window.go.main.App.DeleteItem(id)
    const index = mockHistory.findIndex(i => i.id === id)
    if (index > -1) {
      mockHistory.splice(index, 1)
    }
    await loadHistory()
  } catch (error) {
    console.error('删除失败:', error)
  }
}

const clearAllHistory = async () => {
  if (confirm('确定要清空所有剪贴板历史吗？')) {
    try {
      // 实际项目中使用: await window.go.main.App.ClearHistory()
      mockHistory.length = 0
      await loadHistory()
    } catch (error) {
      console.error('清空失败:', error)
    }
  }
}

const minimizeWindow = () => {
  // 实际项目中使用: window.go.main.App.MinimizeWindow()
  console.log('最小化窗口')
}

const closeWindow = () => {
  // 实际项目中使用: window.go.main.App.CloseWindow()
  console.log('关闭窗口')
}

const clearSearch = () => {
  searchQuery.value = ''
  handleSearch()
  searchInput.value?.focus()
}

const handleKeyDown = (e) => {
  if (e.key === 'Escape') {
    // 实际项目中使用: window.go.main.App.HideWindow()
    console.log('隐藏窗口')
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (selectedIndex.value < historyItems.value.length - 1) {
      selectedIndex.value++
      scrollToSelected()
    }
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (selectedIndex.value > 0) {
      selectedIndex.value--
      scrollToSelected()
    }
  } else if (e.key === 'Enter') {
    e.preventDefault()
    if (historyItems.value[selectedIndex.value]) {
      copyToClipboard(historyItems.value[selectedIndex.value].id)
    }
  } else if (e.key === 'Delete' && historyItems.value[selectedIndex.value]) {
    e.preventDefault()
    deleteItem(historyItems.value[selectedIndex.value].id)
  }
}

const scrollToSelected = () => {
  const items = document.querySelectorAll('.history-item')
  const selected = items[selectedIndex.value]
  if (selected) {
    selected.scrollIntoView({ behavior: 'smooth', block: 'nearest' })
  }
}

const startDrag = (e) => {
  // 实际项目中使用Wails的窗口拖动功能
  console.log('开始拖动窗口')
}

const truncateText = (text, maxLength) => {
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

const formatTime = (timestamp) => {
  const date = new Date(timestamp * 1000)
  const now = new Date()
  const diff = now - date

  if (diff < 60000) return '刚刚'
  if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前'
  if (diff < 86400000) return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  if (diff < 172800000) return '昨天 ' + date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  return date.toLocaleString('zh-CN', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}

onMounted(async () => {
  await loadHistory()
  searchInput.value?.focus()

  // 监听新剪贴板事件
  // 实际项目中使用:
  // const unbind = runtime.EventsOn('clipboard:new', (item) => {
  //   mockHistory.unshift(item)
  //   loadHistory()
  // })
})

onUnmounted(() => {
  // 实际项目中使用: runtime.EventsOff('clipboard:new')
})
</script>

<style scoped>
.app-container {
  display: flex;
  flex-direction: column;
  height: var(--app-height);
  background-color: #1e1e1e;
  border: 1px solid #333;
  border-radius: 8px;
  overflow: hidden;
}

.title-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  background-color: #252525;
  border-bottom: 1px solid #333;
  cursor: move;
  user-select: none;
}

.app-title {
  font-size: 14px;
  font-weight: 500;
  color: #e0e0e0;
}

.window-controls {
  display: flex;
  gap: 4px;
}

.control-btn {
  width: 24px;
  height: 24px;
  border: none;
  background: transparent;
  color: #888;
  cursor: pointer;
  font-size: 12px;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
}

.control-btn:hover {
  background-color: #3a3a3a;
  color: #e0e0e0;
}

.control-btn.close:hover {
  background-color: #e81123;
  color: white;
}

.search-container {
  position: relative;
  padding: 12px 16px;
  background-color: #252525;
  border-bottom: 1px solid #333;
}

.search-input {
  width: 100%;
  padding: 10px 32px 10px 12px;
  font-size: 14px;
  background-color: #2a2a2a;
  border: 1px solid #404040;
  border-radius: 6px;
  color: #e0e0e0;
  outline: none;
  transition: border-color 0.2s;
}

.search-input:focus {
  border-color: #0078d4;
}

.search-input::placeholder {
  color: #666;
}

.clear-btn {
  position: absolute;
  right: 24px;
  top: 50%;
  transform: translateY(-50%);
  width: 20px;
  height: 20px;
  border: none;
  background: transparent;
  color: #888;
  cursor: pointer;
  font-size: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  transition: all 0.2s;
}

.clear-btn:hover {
  background-color: #3a3a3a;
  color: #e0e0e0;
}

.history-container {
  flex: 1;
  overflow-y: auto;
  background-color: #1e1e1e;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #666;
  text-align: center;
}

.empty-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.empty-state p {
  margin: 4px 0;
  font-size: 14px;
}

.empty-hint {
  font-size: 12px !important;
  color: #555;
}

.history-list {
  padding: 0;
}

.history-item {
  padding: 12px 16px;
  border-bottom: 1px solid #2a2a2a;
  cursor: pointer;
  transition: background-color 0.15s;
}

.history-item:hover,
.history-item.active {
  background-color: #2a2a2a;
}

.item-preview {
  font-size: 14px;
  line-height: 1.5;
  color: #e0e0e0;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.item-time {
  font-size: 11px;
  color: #666;
}

.delete-btn {
  border: none;
  background: transparent;
  color: #666;
  cursor: pointer;
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 4px;
  opacity: 0;
  transition: all 0.2s;
}

.history-item:hover .delete-btn,
.history-item.active .delete-btn {
  opacity: 1;
}

.delete-btn:hover {
  background-color: #3a3a3a;
  color: #e81123;
}

.status-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  background-color: #252525;
  border-top: 1px solid #333;
}

.status-text {
  font-size: 12px;
  color: #666;
}

.clear-all-btn {
  font-size: 12px;
  color: #888;
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.2s;
}

.clear-all-btn:hover {
  color: #e81123;
  background-color: rgba(232, 17, 35, 0.1);
}
</style>
