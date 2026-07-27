<template>
  <div class="thinking-steps" v-if="steps.length > 0">
    <div class="thinking-header" @click="expanded = !expanded">
      <el-icon class="thinking-icon" :class="{ spinning: isLoading }">
        <Loading v-if="isLoading" />
        <CircleCheck v-else />
      </el-icon>
      <span class="thinking-label">{{ isLoading ? '思考中...' : '思考过程' }}</span>
      <el-icon class="expand-icon" :class="{ expanded }"><ArrowRight /></el-icon>
    </div>
    <transition name="fade">
      <div v-show="expanded" class="thinking-body">
        <div
          v-for="(step, idx) in steps"
          :key="idx"
          class="step-item"
          :class="{ active: idx === steps.length - 1 && isLoading }"
        >
          <div class="step-dot"></div>
          <span class="step-text">{{ step.content }}</span>
        </div>
      </div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Loading, CircleCheck, ArrowRight } from '@element-plus/icons-vue'
import type { ThinkingStep } from '@/utils/sse'

defineProps<{
  steps: ThinkingStep[]
  isLoading?: boolean
}>()

const expanded = ref(true)
</script>

<style scoped>
.thinking-steps {
  margin-bottom: 10px;
  border-radius: 10px;
  background: #f8f9fb;
  border: 1px solid #ebeef5;
  overflow: hidden;
}

.thinking-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  cursor: pointer;
  user-select: none;
}

.thinking-icon {
  color: #409eff;
  font-size: 14px;
}

.thinking-icon.spinning {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.thinking-label {
  font-size: 12px;
  color: #909399;
  flex: 1;
}

.expand-icon {
  font-size: 12px;
  color: #c0c4cc;
  transition: transform 0.2s;
}

.expand-icon.expanded {
  transform: rotate(90deg);
}

.thinking-body {
  padding: 0 12px 10px 12px;
}

.step-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;
  font-size: 12px;
  color: #606266;
}

.step-item.active {
  color: #409eff;
}

.step-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #c0c4cc;
  flex-shrink: 0;
}

.step-item.active .step-dot {
  background: #409eff;
  animation: pulse 1s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
}
</style>
