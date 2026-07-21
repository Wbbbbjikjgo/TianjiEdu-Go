<template>
  <div class="layout">
    <!-- 顶部导航 -->
    <header class="header">
      <div class="header-inner">
        <div class="header-left">
          <h1 class="logo" @click="$router.push('/')">
            <span class="logo-text">天机学堂</span>
            <span class="logo-sub">TIANJI ONLINE SCHOOL</span>
          </h1>
        </div>

        <!-- 搜索框 -->
        <div class="header-search">
          <el-input
            v-model="searchKeyword"
            placeholder="搜索课程、讲师、知识..."
            clearable
            @keyup.enter="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </div>

        <div class="header-right">
          <!-- 购物车 -->
          <div class="header-icon-btn" title="购物车" @click="$router.push('/cart')">
            <el-icon :size="20"><ShoppingCart /></el-icon>
          </div>
          <!-- 学习中心 -->
          <div class="header-link" @click="$router.push('/study')">
            <el-icon :size="16"><Reading /></el-icon>
            <span>学习中心</span>
          </div>

          <!-- 用户信息 -->
          <template v-if="isLoggedIn">
            <el-dropdown trigger="click" @command="handleCommand">
              <span class="user-info">
                <el-avatar :size="32" :src="userInfo.avatar">
                  {{ userInfo.nickname?.charAt(0) || 'U' }}
                </el-avatar>
                <span class="user-name">{{ userInfo.nickname || '用户' }}</span>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                  <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
          <el-button v-else type="primary" size="small" round @click="$router.push('/login')">
            <el-icon><User /></el-icon>
            登录
          </el-button>
        </div>
      </div>
    </header>

    <!-- 主内容区 -->
    <main class="main-content">
      <router-view />
    </main>

    <!-- AI 悬浮挂件 -->
    <AiFloatingWidget />
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, ShoppingCart, Reading, User } from '@element-plus/icons-vue'
import { logout } from '@/api/auth'
import AiFloatingWidget from '@/components/AiFloatingWidget/index.vue'

const router = useRouter()
const searchKeyword = ref('')

const isLoggedIn = computed(() => !!localStorage.getItem('token'))
const userInfo = computed(() => {
  try {
    return JSON.parse(localStorage.getItem('userInfo') || '{}')
  } catch {
    return {}
  }
})

function handleSearch() {
  if (searchKeyword.value.trim()) {
    router.push({ path: '/course', query: { keyword: searchKeyword.value } })
  }
}

function handleCommand(command: string) {
  if (command === 'logout') {
    logout()
    ElMessage.success('已退出登录')
    router.push('/login')
  } else if (command === 'profile') {
    router.push('/profile')
  }
}
</script>

<style scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f7fa;
}

.header {
  height: 64px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-inner {
  max-width: 1400px;
  margin: 0 auto;
  height: 100%;
  display: flex;
  align-items: center;
  padding: 0 24px;
  gap: 24px;
}

.header-left {
  flex-shrink: 0;
}

.logo {
  display: flex;
  flex-direction: column;
  cursor: pointer;
  margin: 0;
  line-height: 1.2;
}

.logo-text {
  font-size: 22px;
  font-weight: 800;
  background: linear-gradient(135deg, #3b7cff, #67c23a);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.logo-sub {
  font-size: 9px;
  color: #909399;
  letter-spacing: 1px;
  font-weight: 400;
}

.header-search {
  flex: 1;
  max-width: 480px;
}

.header-search :deep(.el-input__wrapper) {
  border-radius: 20px;
  background: #f5f7fa;
  box-shadow: none;
  border: 1px solid #e4e7ed;
  transition: border-color 0.2s;
}

.header-search :deep(.el-input__wrapper:hover),
.header-search :deep(.el-input__wrapper.is-focus) {
  border-color: #409eff;
  box-shadow: none;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 20px;
  flex-shrink: 0;
}

.header-icon-btn {
  cursor: pointer;
  color: #606266;
  padding: 6px;
  border-radius: 8px;
  transition: all 0.2s;
  display: flex;
  align-items: center;
}

.header-icon-btn:hover {
  color: #409eff;
  background: #ecf5ff;
}

.header-link {
  display: flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  color: #606266;
  font-size: 14px;
  padding: 6px 12px;
  border-radius: 8px;
  transition: all 0.2s;
}

.header-link:hover {
  color: #409eff;
  background: #ecf5ff;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 8px;
  transition: background 0.2s;
}

.user-info:hover {
  background: #f0f2f5;
}

.user-name {
  font-size: 14px;
  color: #303133;
  font-weight: 500;
}

.main-content {
  flex: 1;
  overflow: auto;
}
</style>
