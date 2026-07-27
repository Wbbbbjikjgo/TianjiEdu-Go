<template>
  <div class="tool-call-display" v-if="toolCalls.length > 0 || toolResults.length > 0">
    <!-- 工具调用过程 -->
    <div v-for="(call, idx) in toolCalls" :key="'call-' + idx" class="tool-call-item">
      <div class="call-header">
        <el-icon class="call-icon" :class="{ spinning: !hasResult(call.tool) }">
          <Loading v-if="!hasResult(call.tool)" />
          <Connection v-else />
        </el-icon>
        <span class="call-label">{{ call.label }}</span>
        <el-tag size="small" type="info" class="call-api">{{ call.api }}</el-tag>
      </div>
      <!-- 调用参数 -->
      <div v-if="call.params" class="call-params">
        <span v-for="(val, key) in call.params" :key="key" class="param-tag">
          {{ key }}: {{ val }}
        </span>
      </div>
    </div>

    <!-- 工具返回结果（根据render类型渲染不同UI） -->
    <div v-for="(result, idx) in toolResults" :key="'result-' + idx" class="tool-result-item">
      <!-- 课程列表 -->
      <template v-if="result.render === 'course_list'">
        <div class="result-header">
          <el-icon><Reading /></el-icon>
          <span>{{ result.label }}</span>
          <el-tag size="small" type="success">{{ result.count }} 条结果</el-tag>
        </div>
        <div class="cards-grid">
          <div v-for="course in result.result" :key="course.id" class="course-card">
            <div class="card-cover">
              <img :src="course.coverUrl" :alt="course.name" />
              <span v-if="course.free === 1" class="free-badge">免费</span>
            </div>
            <div class="card-info">
              <h4 class="card-title">{{ course.name }}</h4>
              <div class="card-meta">
                <span>⭐ {{ (course.score / 10).toFixed(1) }}</span>
                <span>📚 {{ course.sectionNum }}节</span>
                <span>⏱ {{ formatDuration(course.mediaDuration) }}</span>
              </div>
              <div class="card-footer">
                <span class="price" :class="{ free: course.free === 1 }">
                  {{ course.free === 1 ? '免费' : '¥' + (course.price / 100).toFixed(0) }}
                </span>
                <el-button
                  type="primary" size="small" round
                  :loading="buyingId === course.id"
                  @click="handleBuy(course)"
                >
                  {{ course.free === 1 ? '立即学习' : '立即购买' }}
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 订单信息 -->
      <template v-else-if="result.render === 'order_info'">
        <div class="result-header">
          <el-icon><ShoppingCart /></el-icon>
          <span>{{ result.label }}</span>
        </div>
        <div class="order-panel">
          <div class="order-row"><span>订单号</span><span>{{ result.result.orderId }}</span></div>
          <div class="order-row"><span>课程</span><span>{{ result.result.courseName }}</span></div>
          <div class="order-row"><span>金额</span><span class="price">¥{{ (result.result.price / 100).toFixed(0) }}</span></div>
          <div class="order-row"><span>状态</span><el-tag size="small" type="warning">{{ result.result.status }}</el-tag></div>
        </div>
      </template>

      <!-- 订单列表 -->
      <template v-else-if="result.render === 'order_list'">
        <div class="result-header">
          <el-icon><ShoppingCart /></el-icon>
          <span>{{ result.label }}</span>
          <el-tag size="small" type="success">{{ result.count }} 条</el-tag>
        </div>
        <div class="order-panel">
          <div v-for="order in result.result" :key="order.id" class="order-row">
            <span>订单 {{ order.id }}</span>
            <span>{{ order.amount }}</span>
            <el-tag size="small" type="warning">{{ order.status }}</el-tag>
          </div>
        </div>
      </template>

      <!-- 用户信息 -->
      <template v-else-if="result.render === 'user_info'">
        <div class="result-header">
          <el-icon><User /></el-icon>
          <span>{{ result.label }}</span>
        </div>
        <div class="order-panel">
          <div class="order-row"><span>用户名</span><span>{{ result.result.username }}</span></div>
          <div class="order-row"><span>手机号</span><span>{{ result.result.phone }}</span></div>
          <div class="order-row"><span>已购课程</span><el-tag size="small" type="primary">{{ result.result.purchasedCount }} 门</el-tag></div>
        </div>
      </template>

      <!-- 学习统计 -->
      <template v-else-if="result.render === 'stats'">
        <div class="result-header">
          <el-icon><DataLine /></el-icon>
          <span>{{ result.label }}</span>
        </div>
        <div class="stats-panel">
          <div class="stats-grid">
            <div class="stat-item">
              <span class="stat-value">{{ result.result.purchasedCourses }}</span>
              <span class="stat-label">已购课程</span>
            </div>
            <div class="stat-item">
              <span class="stat-value">{{ result.result.totalCourses }}</span>
              <span class="stat-label">平台总课程</span>
            </div>
            <div class="stat-item">
              <span class="stat-value">{{ result.result.studyDays }}天</span>
              <span class="stat-label">学习天数</span>
            </div>
            <div class="stat-item">
              <span class="stat-value">{{ result.result.totalHours }}h</span>
              <span class="stat-label">累计学习</span>
            </div>
          </div>
          <div v-if="result.result.categories?.length" class="stats-categories">
            <div v-for="cat in result.result.categories" :key="cat.name" class="cat-row">
              <span>{{ cat.name || '未分类' }}</span>
              <el-progress :percentage="Math.round(cat.count / result.result.totalCourses * 100)" :stroke-width="8" :show-text="false" style="flex:1" />
              <span class="cat-count">{{ cat.count }}门</span>
            </div>
          </div>
        </div>
      </template>

      <!-- 系统状态 -->
      <template v-else-if="result.render === 'status'">
        <div class="result-header">
          <el-icon><Monitor /></el-icon>
          <span>{{ result.label }}</span>
        </div>
        <div class="status-panel">
          <div v-for="svc in result.result" :key="svc.port" class="status-row">
            <span class="status-dot" :class="svc.status"></span>
            <span class="status-name">{{ svc.name }}</span>
            <span class="status-port">:{{ svc.port }}</span>
            <el-tag size="small" :type="svc.status === 'online' ? 'success' : 'danger'">{{ svc.status === 'online' ? '运行中' : '离线' }}</el-tag>
            <span class="status-latency">{{ svc.latency }}</span>
          </div>
        </div>
      </template>

      <!-- 空结果 -->
      <template v-else-if="result.render === 'empty'">
        <div class="empty-result">
          <el-icon><InfoFilled /></el-icon>
          <span>{{ typeof result.result === 'string' ? result.result : '无数据' }}</span>
        </div>
      </template>

      <!-- 通用JSON/文本结果 -->
      <template v-else>
        <div class="result-header">
          <el-icon><Document /></el-icon>
          <span>{{ result.label }}</span>
        </div>
        <div class="generic-result">
          <pre v-if="typeof result.result === 'object'">{{ JSON.stringify(result.result, null, 2) }}</pre>
          <span v-else>{{ result.result }}</span>
        </div>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Loading, Connection, Reading, ShoppingCart, InfoFilled, Document, User, DataLine, Monitor } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { ToolCallEvent, ToolResultEvent } from '@/utils/sse'
import { createOrder } from '@/api/aigc'

const props = defineProps<{
  toolCalls: ToolCallEvent[]
  toolResults: ToolResultEvent[]
}>()

const buyingId = ref<number | null>(null)

function hasResult(tool: string): boolean {
  return props.toolResults.some(r => r.tool === tool)
}

function formatDuration(seconds: number): string {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (h > 0) return `${h}h${m}m`
  return `${m}分钟`
}

async function handleBuy(course: any) {
  if (course.free === 1) {
    ElMessage.success(`已开始学习「${course.name}」`)
    return
  }
  buyingId.value = course.id
  try {
    const result = await createOrder(course.id)
    ElMessage.success(`下单成功！${result.courseName} - ¥${(result.price / 100).toFixed(0)} (${result.status})`)
  } catch (e: any) {
    ElMessage.error(e.message || '下单失败')
  } finally {
    buyingId.value = null
  }
}
</script>

<style scoped>
.tool-call-display {
  margin-bottom: 10px;
}

/* 工具调用 */
.tool-call-item {
  background: #f0f7ff;
  border: 1px solid #d9ecff;
  border-radius: 10px;
  padding: 10px 12px;
  margin-bottom: 8px;
}

.call-header {
  display: flex;
  align-items: center;
  gap: 6px;
}

.call-icon {
  color: #409eff;
  font-size: 14px;
}

.call-icon.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.call-label {
  font-size: 13px;
  font-weight: 500;
  color: #303133;
}

.call-api {
  font-family: 'Consolas', monospace;
  font-size: 11px;
}

.call-params {
  margin-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.param-tag {
  font-size: 11px;
  color: #606266;
  background: #fff;
  border: 1px solid #e4e7ed;
  padding: 2px 8px;
  border-radius: 4px;
  font-family: 'Consolas', monospace;
}

/* 工具结果 */
.tool-result-item {
  margin-bottom: 10px;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #606266;
  font-weight: 500;
  margin-bottom: 8px;
}

/* 课程卡片 */
.cards-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}

@media (max-width: 700px) {
  .cards-grid { grid-template-columns: 1fr; }
}

.course-card {
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e4e7ed;
  overflow: hidden;
  transition: all 0.2s;
}

.course-card:hover {
  border-color: #d9ecff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.1);
  transform: translateY(-2px);
}

.card-cover {
  position: relative;
  height: 90px;
  background: #f0f2f5;
}

.card-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.free-badge {
  position: absolute;
  top: 6px;
  right: 6px;
  background: #67c23a;
  color: #fff;
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 8px;
}

.card-info {
  padding: 8px 10px;
}

.card-title {
  font-size: 12px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.card-meta {
  display: flex;
  gap: 8px;
  font-size: 11px;
  color: #909399;
  margin-bottom: 6px;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.price {
  font-size: 15px;
  font-weight: 700;
  color: #f56c6c;
}

.price.free {
  color: #67c23a;
  font-size: 13px;
}

/* 订单面板 */
.order-panel {
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 10px;
  padding: 12px;
}

.order-row {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  font-size: 13px;
  color: #303133;
  border-bottom: 1px solid #f5f7fa;
}

.order-row:last-child {
  border-bottom: none;
}

/* 空结果 */
.empty-result {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #909399;
  font-size: 13px;
  padding: 8px 0;
}

/* 通用结果 */
.generic-result {
  background: #f8f9fb;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 10px;
  font-size: 12px;
  overflow-x: auto;
}

.generic-result pre {
  margin: 0;
  font-family: 'Consolas', monospace;
  white-space: pre-wrap;
}

/* 学习统计 */
.stats-panel {
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 10px;
  padding: 12px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
  margin-bottom: 10px;
}

.stat-item {
  text-align: center;
  padding: 8px 4px;
  background: #f0f7ff;
  border-radius: 8px;
}

.stat-value {
  display: block;
  font-size: 18px;
  font-weight: 700;
  color: #409eff;
}

.stat-label {
  font-size: 11px;
  color: #909399;
}

.stats-categories {
  border-top: 1px solid #f0f2f5;
  padding-top: 8px;
}

.cat-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: #606266;
  padding: 4px 0;
}

.cat-count {
  font-size: 11px;
  color: #909399;
  min-width: 30px;
}

/* 系统状态 */
.status-panel {
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 10px;
  padding: 12px;
}

.status-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 0;
  font-size: 13px;
  border-bottom: 1px solid #f5f7fa;
}

.status-row:last-child {
  border-bottom: none;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #f56c6c;
}

.status-dot.online {
  background: #67c23a;
}

.status-name {
  font-weight: 500;
  color: #303133;
}

.status-port {
  font-family: 'Consolas', monospace;
  font-size: 11px;
  color: #909399;
}

.status-latency {
  margin-left: auto;
  font-size: 11px;
  color: #909399;
  font-family: 'Consolas', monospace;
}
</style>
