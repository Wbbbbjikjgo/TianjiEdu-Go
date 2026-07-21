<template>
  <div class="home-page">
    <div class="home-container">
      <!-- 左侧分类导航 -->
      <aside class="category-sidebar">
        <div
          v-for="cat in mainCategories"
          :key="cat.id"
          class="category-item"
          :class="{ active: activeCategory === cat.id }"
          @mouseenter="activeCategory = cat.id"
        >
          <span class="cat-icon">{{ cat.icon }}</span>
          <span class="cat-name">{{ cat.name }}</span>
        </div>
      </aside>

      <!-- 右侧内容区 -->
      <div class="content-area">
        <!-- Banner 轮播 -->
        <section class="banner-section">
          <el-carousel height="320px" :interval="5000" arrow="hover">
            <el-carousel-item v-for="banner in banners" :key="banner.id">
              <div class="banner-item" :style="{ background: banner.bgColor }">
                <div class="banner-text">
                  <h2>{{ banner.title }}</h2>
                  <p>{{ banner.desc }}</p>
                  <el-button type="primary" round size="small">立即查看</el-button>
                </div>
                <div class="banner-img">
                  <span class="banner-emoji">{{ banner.emoji }}</span>
                </div>
              </div>
            </el-carousel-item>
          </el-carousel>
        </section>

        <!-- 分类标签 -->
        <section class="interest-tags">
          <div class="tags-row">
            <span
              v-for="tag in interestTags"
              :key="tag"
              class="interest-tag"
              :class="{ active: selectedTag === tag }"
              @click="selectedTag = tag"
            >
              {{ tag }}
            </span>
          </div>
          <span class="edit-interest">修改兴趣</span>
        </section>

        <!-- 推荐课程 -->
        <section class="recommend-section">
          <div class="section-header">
            <h3>推荐课程</h3>
            <span class="view-more" @click="$router.push('/course')">查看更多 ></span>
          </div>
          <div class="recommend-layout">
            <!-- 左侧大卡片 -->
            <div class="recommend-main" v-if="featuredCourse">
              <div class="main-card">
                <div class="main-cover">
                  <span class="cover-emoji">📊</span>
                </div>
                <div class="main-info">
                  <h4>{{ featuredCourse.name }}</h4>
                  <p class="main-desc">{{ featuredCourse.description }}</p>
                  <div class="main-meta">
                    <span class="score">⭐ {{ featuredCourse.score }}</span>
                    <span>{{ featuredCourse.sectionNum }}章节</span>
                    <span>{{ featuredCourse.students }}人学习</span>
                  </div>
                  <div class="main-price">
                    <span v-if="featuredCourse.free === 1" class="price-free">免费</span>
                    <span v-else class="price-paid">¥{{ (featuredCourse.price / 100).toFixed(2) }}</span>
                  </div>
                </div>
              </div>
            </div>
            <!-- 右侧课程列表 -->
            <div class="recommend-list">
              <div
                v-for="course in sideCourses"
                :key="course.id"
                class="side-course-card"
              >
                <div class="side-cover">
                  <span class="side-emoji">{{ course.emoji }}</span>
                </div>
                <div class="side-info">
                  <h4>{{ course.name }}</h4>
                  <div class="side-meta">
                    <span class="score">⭐ {{ course.score }}</span>
                    <span>{{ course.sectionNum }}章节</span>
                  </div>
                  <div class="side-price">
                    <span v-if="course.free === 1" class="price-free">免费</span>
                    <span v-else class="price-paid">¥{{ (course.price / 100).toFixed(2) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 直播公开课 -->
        <section class="live-section">
          <div class="section-header">
            <h3>直播公开课</h3>
            <span class="view-more">查看更多 ></span>
          </div>
          <div class="live-grid">
            <div v-for="live in liveCourses" :key="live.id" class="live-card">
              <div class="live-cover" :style="{ background: live.bgColor }">
                <span class="live-emoji">{{ live.emoji }}</span>
                <span class="live-badge">直播中</span>
              </div>
              <div class="live-info">
                <h4>{{ live.title }}</h4>
                <p class="live-teacher">{{ live.teacher }}</p>
                <p class="live-time">{{ live.time }}</p>
              </div>
            </div>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const activeCategory = ref(1)
const selectedTag = ref('Java开发')

const mainCategories = [
  { id: 1, name: 'IT·互联网', icon: '💻' },
  { id: 2, name: '设计·创作', icon: '🎨' },
  { id: 3, name: '考证·考试', icon: '📝' },
  { id: 4, name: '职业·职场', icon: '💼' },
  { id: 5, name: '兴趣·生活', icon: '🌟' },
]

const banners = [
  { id: 1, title: 'AI 全栈开发实战', desc: '从零到一构建智能应用，掌握 AI 开发核心技能', bgColor: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)', emoji: '🤖' },
  { id: 2, title: 'Java 架构师成长路线', desc: '系统学习微服务、分布式、高并发架构设计', bgColor: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)', emoji: '☕' },
  { id: 3, title: '前端工程师养成计划', desc: 'Vue3 + React + TypeScript 全面掌握', bgColor: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)', emoji: '🎯' },
]

const interestTags = ['互联网产品', 'Java开发', '平面设计', '直播电商', '办公软件']

const featuredCourse = {
  id: 1,
  name: 'Hadoop 3.x 大数据从入门到实战',
  description: '系统学习大数据生态，掌握 Hadoop、Spark、Flink 等核心技术栈',
  score: 4.9,
  sectionNum: 68,
  students: 3256,
  free: 0,
  price: 39900,
}

const sideCourses = [
  { id: 2, name: 'Java零基础入门到精通', emoji: '☕', score: 4.8, sectionNum: 48, free: 0, price: 19900 },
  { id: 3, name: 'Go语言微服务实战', emoji: '🔧', score: 4.9, sectionNum: 36, free: 0, price: 29900 },
  { id: 4, name: 'Vue3 + TypeScript前端开发', emoji: '🖥️', score: 4.7, sectionNum: 32, free: 1, price: 0 },
  { id: 5, name: 'MySQL数据库优化', emoji: '🗄️', score: 4.6, sectionNum: 24, free: 0, price: 9900 },
]

const liveCourses = [
  { id: 1, title: 'AI大模型应用开发实战', teacher: '张老师', time: '今晚 20:00', emoji: '🧠', bgColor: 'linear-gradient(135deg, #667eea, #764ba2)' },
  { id: 2, title: 'Spring Boot 3 快速上手', teacher: '李老师', time: '明天 19:30', emoji: '🚀', bgColor: 'linear-gradient(135deg, #f093fb, #f5576c)' },
  { id: 3, title: 'React18 新特性详解', teacher: '王老师', time: '周六 10:00', emoji: '⚛️', bgColor: 'linear-gradient(135deg, #4facfe, #00f2fe)' },
  { id: 4, title: 'Docker + K8s 部署实战', teacher: '赵老师', time: '周日 14:00', emoji: '🐳', bgColor: 'linear-gradient(135deg, #43e97b, #38f9d7)' },
]
</script>

<style scoped>
.home-page {
  background: #f5f7fa;
  min-height: calc(100vh - 64px);
}

.home-container {
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 24px;
}

/* 左侧分类 */
.category-sidebar {
  width: 180px;
  flex-shrink: 0;
  padding: 20px 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.category-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 16px;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
  font-size: 14px;
  color: #303133;
}

.category-item:hover,
.category-item.active {
  background: #ecf5ff;
  color: #409eff;
}

.cat-icon {
  font-size: 18px;
}

.cat-name {
  font-weight: 500;
}

/* 右侧内容 */
.content-area {
  flex: 1;
  padding: 20px 0 20px 20px;
  min-width: 0;
}

/* Banner */
.banner-section {
  border-radius: 12px;
  overflow: hidden;
  margin-bottom: 20px;
}

.banner-item {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 40px 48px;
  border-radius: 12px;
}

.banner-text {
  flex: 1;
  color: #fff;
}

.banner-text h2 {
  font-size: 28px;
  font-weight: 700;
  margin-bottom: 12px;
}

.banner-text p {
  font-size: 15px;
  opacity: 0.9;
  margin-bottom: 20px;
}

.banner-img {
  flex-shrink: 0;
}

.banner-emoji {
  font-size: 100px;
  filter: drop-shadow(0 4px 12px rgba(0, 0, 0, 0.2));
}

/* 兴趣标签 */
.interest-tags {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 24px;
}

.tags-row {
  display: flex;
  gap: 10px;
}

.interest-tag {
  padding: 6px 16px;
  border-radius: 16px;
  font-size: 13px;
  color: #606266;
  background: #fff;
  cursor: pointer;
  transition: all 0.2s;
  border: 1px solid #e4e7ed;
}

.interest-tag:hover,
.interest-tag.active {
  color: #409eff;
  background: #ecf5ff;
  border-color: #d9ecff;
}

.edit-interest {
  font-size: 12px;
  color: #909399;
  cursor: pointer;
}

.edit-interest:hover {
  color: #409eff;
}

/* 推荐课程 */
.recommend-section {
  margin-bottom: 32px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.section-header h3 {
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.view-more {
  font-size: 13px;
  color: #909399;
  cursor: pointer;
}

.view-more:hover {
  color: #409eff;
}

.recommend-layout {
  display: flex;
  gap: 16px;
}

.recommend-main {
  flex-shrink: 0;
  width: 320px;
}

.main-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.05);
  height: 100%;
}

.main-cover {
  height: 180px;
  background: linear-gradient(135deg, #667eea, #764ba2);
  display: flex;
  align-items: center;
  justify-content: center;
}

.cover-emoji {
  font-size: 72px;
  filter: drop-shadow(0 4px 8px rgba(0, 0, 0, 0.2));
}

.main-info {
  padding: 16px;
}

.main-info h4 {
  font-size: 15px;
  color: #303133;
  margin-bottom: 8px;
  font-weight: 600;
}

.main-desc {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-bottom: 10px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.main-meta {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: #909399;
  margin-bottom: 8px;
}

.main-meta .score {
  color: #e6a23c;
}

.main-price {
  font-size: 18px;
  font-weight: 700;
}

.recommend-list {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.side-course-card {
  display: flex;
  gap: 12px;
  background: #fff;
  border-radius: 10px;
  padding: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  cursor: pointer;
  transition: all 0.2s;
}

.side-course-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
  transform: translateY(-1px);
}

.side-cover {
  width: 80px;
  height: 60px;
  border-radius: 8px;
  background: #f0f2f5;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.side-emoji {
  font-size: 28px;
}

.side-info {
  flex: 1;
  min-width: 0;
}

.side-info h4 {
  font-size: 13px;
  color: #303133;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.side-meta {
  display: flex;
  gap: 10px;
  font-size: 11px;
  color: #909399;
  margin-bottom: 4px;
}

.side-meta .score {
  color: #e6a23c;
}

.side-price {
  font-size: 14px;
  font-weight: 600;
}

/* 直播公开课 */
.live-section {
  margin-bottom: 32px;
}

.live-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.live-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  cursor: pointer;
  transition: all 0.3s;
}

.live-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.live-cover {
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.live-emoji {
  font-size: 48px;
  filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.2));
}

.live-badge {
  position: absolute;
  top: 8px;
  left: 8px;
  background: #f56c6c;
  color: #fff;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
}

.live-info {
  padding: 12px;
}

.live-info h4 {
  font-size: 13px;
  color: #303133;
  margin-bottom: 6px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.live-teacher {
  font-size: 12px;
  color: #909399;
  margin-bottom: 2px;
}

.live-time {
  font-size: 11px;
  color: #409eff;
}

.price-free {
  color: #67c23a;
}

.price-paid {
  color: #f56c6c;
}

@media (max-width: 1024px) {
  .category-sidebar {
    display: none;
  }

  .recommend-layout {
    flex-direction: column;
  }

  .recommend-main {
    width: 100%;
  }

  .live-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
