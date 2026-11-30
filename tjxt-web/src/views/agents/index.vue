<template>
  <div class="agents-page">
    <div class="page-head">
      <div>
        <h2>A2A 智能体中心</h2>
        <p class="sub">每个业务模块是一个独立 Agent，对外暴露可调用的工具（MCP/Tool）</p>
      </div>
      <div class="metrics" v-if="metrics">
        <span>调用总数：<b>{{ metrics.total ?? 0 }}</b></span>
        <span>错误数：<b>{{ metrics.errors ?? 0 }}</b></span>
      </div>
    </div>

    <el-row :gutter="16">
      <el-col v-for="a in agents" :key="a.name" :xs="24" :sm="12" :md="8" :lg="6">
        <el-card class="agent-card" shadow="hover" @click="openTools(a)">
          <div class="agent-title">
            <span class="dot"></span>
            <span class="name">{{ a.agentName }}</span>
            <el-tag size="small" type="info">{{ a.version }}</el-tag>
          </div>
          <div class="desc">{{ a.description }}</div>
          <div class="tags">
            <el-tag v-for="s in a.skills" :key="s" size="small" effect="plain">{{ s }}</el-tag>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="dialogVisible" :title="`${current?.agentName} · 工具列表`" width="720px">
      <el-table :data="tools" size="small" max-height="420">
        <el-table-column prop="name" label="工具" width="160" />
        <el-table-column prop="description" label="说明" />
        <el-table-column label="必填" width="140">
          <template #default="{ row }">
            <span v-if="row.required?.length">{{ row.required.join(', ') }}</span>
            <span v-else class="muted">-</span>
          </template>
        </el-table-column>
        <el-table-column label="敏感" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.sensitive" type="danger" size="small">需确认</el-tag>
            <span v-else class="muted">-</span>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { getAgents, getAgentTools, getMetrics, type AgentInfo, type AgentTool } from '@/api/a2a'

const agents = ref<AgentInfo[]>([])
const tools = ref<AgentTool[]>([])
const current = ref<AgentInfo | null>(null)
const dialogVisible = ref(false)
const metrics = ref<Record<string, any> | null>(null)

onMounted(async () => {
  try {
    agents.value = await getAgents()
    metrics.value = await getMetrics().catch(() => null)
  } catch {
    ElMessage.error('加载智能体失败')
  }
})

async function openTools(a: AgentInfo) {
  current.value = a
  dialogVisible.value = true
  try {
    tools.value = await getAgentTools(a.name)
  } catch {
    tools.value = []
  }
}
</script>

<style scoped>
.agents-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 28px 24px;
}
.page-head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  margin-bottom: 20px;
}
.page-head h2 {
  margin: 0 0 6px;
  color: #303133;
}
.sub {
  margin: 0;
  color: #909399;
  font-size: 13px;
}
.metrics {
  display: flex;
  gap: 20px;
  color: #606266;
  font-size: 13px;
}
.metrics b {
  color: #3b7cff;
}
.agent-card {
  margin-bottom: 16px;
  cursor: pointer;
  border-radius: 12px;
}
.agent-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #67c23a;
}
.name {
  font-weight: 600;
  color: #303133;
}
.desc {
  font-size: 13px;
  color: #606266;
  min-height: 38px;
  margin-bottom: 10px;
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.muted {
  color: #c0c4cc;
}
</style>
