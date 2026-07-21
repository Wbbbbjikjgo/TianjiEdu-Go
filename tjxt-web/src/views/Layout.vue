<template>
  <div class="layout">
    <!-- 顶部导航 -->
    <header class="header">
      <div class="header-left">
        <h1 class="logo" @click="$router.push('/')">
          <span class="logo-icon">🎓</span>
          <span class="logo-text">天机学堂</span>
        </h1>
      </div>
      <nav class="header-nav">
        <router-link to="/" class="nav-item" :class="{ active: $route.path === '/' }">
          <el-icon><HomeFilled /></el-icon>
          <span>首页</span>
        </router-link>
        <router-link to="/chat" class="nav-item" :class="{ active: $route.path === '/chat' }">
          <el-icon><ChatDotRound /></el-icon>
          <span>AI对话</span>
        </router-link>
        <router-link to="/course" class="nav-item" :class="{ active: $route.path === '/course' }">
          <el-icon><Reading /></el-icon>
          <span>课程中心</span>
        </router-link>
      </nav>
      <div class="header-right">
        <el-button type="primary" size="small" round>
          <el-icon><User /></el-icon>
          登录
        </el-button>
      </div>
    </header>

    <!-- 主内容区 -->
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
import { HomeFilled, ChatDotRound, Reading, User } from '@element-plus/icons-vue'
</script>

<style scoped>
.layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f5f7fa;
}

.header {
  height: 60px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  padding: 0 24px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);
  position: sticky;
  top: 0;
  z-index: 100;
}

.header-left {
  flex-shrink: 0;
}

.logo {
  display: flex;
  align-items: center;
  cursor: pointer;
  margin: 0;
  font-size: 20px;
  color: #303133;
}

.logo-icon {
  font-size: 28px;
  margin-right: 8px;
}

.logo-text {
  font-weight: 700;
  background: linear-gradient(135deg, #409eff, #67c23a);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.header-nav {
  display: flex;
  gap: 8px;
  margin-left: 48px;
  flex: 1;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 16px;
  border-radius: 8px;
  text-decoration: none;
  color: #606266;
  font-size: 14px;
  transition: all 0.2s;
}

.nav-item:hover {
  background: #f0f2f5;
  color: #409eff;
}

.nav-item.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 500;
}

.header-right {
  flex-shrink: 0;
}

.main-content {
  flex: 1;
  overflow: auto;
}
</style>
