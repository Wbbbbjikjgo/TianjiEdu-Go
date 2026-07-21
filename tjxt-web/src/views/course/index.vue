<template>
  <div class="course-page">
    <div class="page-header">
      <h2>课程中心</h2>
      <div class="search-bar">
        <el-input
          v-model="keyword"
          placeholder="搜索课程..."
          clearable
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
      </div>
    </div>

    <!-- 分类筛选 -->
    <div class="category-filter">
      <el-tag
        v-for="cat in categories"
        :key="cat.id"
        :type="selectedCategory === cat.id ? '' : 'info'"
        class="category-tag"
        @click="filterByCategory(cat.id)"
      >
        {{ cat.name }}
      </el-tag>
    </div>

    <!-- 课程列表 -->
    <div class="course-grid">
      <div class="course-card" v-for="course in courseList" :key="course.id">
        <div class="course-cover">
          <img :src="course.coverUrl || 'https://via.placeholder.com/300x170'" :alt="course.name" />
          <span v-if="course.free === 1" class="free-badge">免费</span>
        </div>
        <div class="course-info">
          <h4>{{ course.name }}</h4>
          <div class="course-meta">
            <span>⭐ {{ course.score || '暂无' }}</span>
            <span>{{ course.sectionNum }}章节</span>
          </div>
          <div class="course-bottom">
            <span v-if="course.free === 1" class="price-free">免费</span>
            <span v-else class="price-paid">¥{{ (course.price / 100).toFixed(2) }}</span>
            <el-button type="primary" size="small" text>查看详情</el-button>
          </div>
        </div>
      </div>
    </div>

    <!-- 空状态 -->
    <el-empty v-if="courseList.length === 0" description="暂无课程" />

    <!-- 分页 -->
    <div class="pagination" v-if="total > pageSize">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        @current-change="loadCourses"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'

interface Course {
  id: number
  name: string
  coverUrl: string
  free: number
  price: number
  score: number
  sectionNum: number
}

interface Category {
  id: number
  name: string
}

const keyword = ref('')
const page = ref(1)
const pageSize = 12
const total = ref(0)
const selectedCategory = ref(0)
const courseList = ref<Course[]>([])
const categories = ref<Category[]>([
  { id: 0, name: '全部' },
  { id: 1, name: '前端开发' },
  { id: 2, name: '后端开发' },
  { id: 3, name: '数据库' },
  { id: 4, name: '人工智能' },
])

onMounted(() => {
  loadCourses()
})

function loadCourses() {
  // TODO: 调用后端API获取课程列表
  // 暂时使用模拟数据
  courseList.value = [
    { id: 1, name: 'Java零基础入门到精通', coverUrl: '', free: 0, price: 19900, score: 4.8, sectionNum: 48 },
    { id: 2, name: 'Go语言微服务实战', coverUrl: '', free: 0, price: 29900, score: 4.9, sectionNum: 36 },
    { id: 3, name: 'Vue3 + TypeScript前端开发', coverUrl: '', free: 1, price: 0, score: 4.7, sectionNum: 32 },
    { id: 4, name: 'MySQL数据库优化', coverUrl: '', free: 0, price: 9900, score: 4.6, sectionNum: 24 },
    { id: 5, name: 'Spring Boot 3实战', coverUrl: '', free: 0, price: 24900, score: 4.8, sectionNum: 42 },
    { id: 6, name: 'Redis缓存技术', coverUrl: '', free: 1, price: 0, score: 4.5, sectionNum: 18 },
  ]
  total.value = courseList.value.length
}

function handleSearch() {
  page.value = 1
  loadCourses()
}

function filterByCategory(catId: number) {
  selectedCategory.value = catId
  loadCourses()
}
</script>

<style scoped>
.course-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-header h2 {
  font-size: 24px;
  color: #303133;
}

.search-bar {
  width: 300px;
}

.category-filter {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.category-tag {
  cursor: pointer;
  transition: all 0.2s;
}

.category-tag:hover {
  transform: translateY(-1px);
}

.course-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
}

.course-card {
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  transition: all 0.3s;
  cursor: pointer;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.1);
}

.course-cover {
  position: relative;
  height: 160px;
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
  padding: 14px;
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
  margin-bottom: 12px;
}

.course-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.price-free {
  color: #67c23a;
  font-weight: 600;
}

.price-paid {
  color: #f56c6c;
  font-weight: 600;
  font-size: 16px;
}

.pagination {
  display: flex;
  justify-content: center;
  margin-top: 32px;
}

@media (max-width: 768px) {
  .course-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
</style>
