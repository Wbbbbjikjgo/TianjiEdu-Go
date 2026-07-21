<template>
  <div class="home-page">
    <!-- Hero区域 -->
    <section class="hero">
      <div class="hero-content">
        <h1>欢迎来到<span class="highlight">天机学堂</span></h1>
        <p class="hero-desc">AI驱动的智能学习平台，让学习更高效、更有趣</p>
        <div class="hero-actions">
          <el-button type="primary" size="large" round @click="$router.push('/chat')">
            <el-icon><ChatDotRound /></el-icon>
            开始AI对话
          </el-button>
          <el-button size="large" round @click="$router.push('/course')">
            <el-icon><Reading /></el-icon>
            浏览课程
          </el-button>
        </div>
      </div>
    </section>

    <!-- 功能特色 -->
    <section class="features">
      <h2 class="section-title">平台特色</h2>
      <div class="feature-grid">
        <div class="feature-card" v-for="feature in features" :key="feature.title">
          <div class="feature-icon">{{ feature.icon }}</div>
          <h3>{{ feature.title }}</h3>
          <p>{{ feature.desc }}</p>
        </div>
      </div>
    </section>

    <!-- 热门课程 -->
    <section class="hot-courses">
      <h2 class="section-title">热门课程</h2>
      <div class="course-grid">
        <div class="course-card" v-for="course in courses" :key="course.id">
          <div class="course-cover">
            <img :src="course.coverUrl || 'https://via.placeholder.com/300x170'" :alt="course.name" />
            <span v-if="course.free === 1" class="free-badge">免费</span>
          </div>
          <div class="course-info">
            <h4>{{ course.name }}</h4>
            <div class="course-meta">
              <span class="score">⭐ {{ course.score || '暂无评分' }}</span>
              <span class="students">{{ course.sectionNum || 0 }}章节</span>
            </div>
            <div class="course-price">
              <span v-if="course.free === 1" class="price-free">免费</span>
              <span v-else class="price-paid">¥{{ (course.price / 100).toFixed(2) }}</span>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ChatDotRound, Reading } from '@element-plus/icons-vue'

const features = [
  { icon: '🤖', title: 'AI智能助手', desc: '7x24小时在线，随时解答你的学习问题' },
  { icon: '📚', title: '精品课程', desc: '涵盖前端、后端、数据库等多领域课程' },
  { icon: '🎯', title: '个性化推荐', desc: '根据你的水平和目标，推荐最适合的课程' },
  { icon: '💬', title: '互动学习', desc: '与AI对话式学习，边问边学更高效' },
]

const courses = ref([
  { id: 1, name: 'Java零基础入门到精通', coverUrl: '', free: 0, price: 19900, score: 4.8, sectionNum: 48 },
  { id: 2, name: 'Go语言微服务实战', coverUrl: '', free: 0, price: 29900, score: 4.9, sectionNum: 36 },
  { id: 3, name: 'Vue3 + TypeScript前端开发', coverUrl: '', free: 1, price: 0, score: 4.7, sectionNum: 32 },
  { id: 4, name: 'MySQL数据库优化', coverUrl: '', free: 0, price: 9900, score: 4.6, sectionNum: 24 },
])
</script>

<style scoped>
.home-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 24px;
}

/* Hero */
.hero {
  text-align: center;
  padding: 80px 0 60px;
}

.hero h1 {
  font-size: 42px;
  color: #303133;
  margin-bottom: 16px;
}

.highlight {
  background: linear-gradient(135deg, #409eff, #67c23a);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
}

.hero-desc {
  font-size: 18px;
  color: #909399;
  margin-bottom: 32px;
}

.hero-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
}

/* Features */
.features {
  padding: 60px 0;
}

.section-title {
  font-size: 28px;
  text-align: center;
  margin-bottom: 40px;
  color: #303133;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 24px;
}

.feature-card {
  background: #fff;
  border-radius: 12px;
  padding: 32px 24px;
  text-align: center;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s, box-shadow 0.3s;
}

.feature-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.feature-icon {
  font-size: 40px;
  margin-bottom: 16px;
}

.feature-card h3 {
  font-size: 16px;
  color: #303133;
  margin-bottom: 8px;
}

.feature-card p {
  font-size: 13px;
  color: #909399;
}

/* Hot Courses */
.hot-courses {
  padding: 60px 0;
}

.course-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 24px;
}

.course-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s;
  cursor: pointer;
}

.course-card:hover {
  transform: translateY(-4px);
}

.course-cover {
  position: relative;
  height: 170px;
  background: #f0f2f5;
}

.course-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.free-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  background: #67c23a;
  color: #fff;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.course-info {
  padding: 16px;
}

.course-info h4 {
  font-size: 14px;
  color: #303133;
  margin-bottom: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.course-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
}

.score {
  color: #e6a23c;
}

.course-price {
  font-size: 16px;
  font-weight: 600;
}

.price-free {
  color: #67c23a;
}

.price-paid {
  color: #f56c6c;
}

@media (max-width: 768px) {
  .feature-grid,
  .course-grid {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .hero h1 {
    font-size: 28px;
  }
}
</style>
