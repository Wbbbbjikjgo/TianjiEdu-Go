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
    <div class="course-grid" v-loading="loading">
      <div class="course-card" v-for="course in courseList" :key="course.id">
        <div class="course-cover">
          <img :src="course.coverUrl || defaultCover" :alt="course.name" />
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
    <el-empty v-if="!loading && courseList.length === 0" description="暂无课程" />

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
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { getCoursePage, getCategories, type Course, type Category } from '@/api/course'

const route = useRoute()

const keyword = ref((route.query.keyword as string) || '')
const page = ref(1)
const pageSize = 12
const total = ref(0)
const selectedCategory = ref(0)
const courseList = ref<Course[]>([])
const categories = ref<Category[]>([{ id: 0, name: '全部' }])
const loading = ref(false)

const defaultCover = 'data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMzAwIiBoZWlnaHQ9IjE3MCIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj48cmVjdCB3aWR0aD0iMzAwIiBoZWlnaHQ9IjE3MCIgZmlsbD0iI2YwZjJmNSIvPjx0ZXh0IHg9IjUwJSIgeT0iNTAlIiBkb21pbmFudC1iYXNlbGluZT0ibWlkZGxlIiB0ZXh0LWFuY2hvcj0ibWlkZGxlIiBmb250LWZhbWlseT0ic2Fucy1zZXJpZiIgZm9udC1zaXplPSIxNCIgZmlsbD0iIzkwOTM5OSI+6KGo5a6X5YyFPC90ZXh0Pjwvc3ZnPg=='

onMounted(() => {
  loadCategories()
  loadCourses()
})

watch(() => route.query.keyword, (val) => {
  if (val) {
    keyword.value = val as string
    page.value = 1
    loadCourses()
  }
})

async function loadCourses() {
  loading.value = true
  try {
    const res = await getCoursePage({
      page: page.value,
      pageSize,
      keyword: keyword.value || undefined,
    })
    courseList.value = res.list || []
    total.value = res.total || 0
  } catch {
    // 如果 API 失败，使用空列表
    courseList.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

async function loadCategories() {
  try {
    const res = await getCategories()
    categories.value = [{ id: 0, name: '全部' }, ...res]
  } catch {
    // 使用默认分类
    categories.value = [
      { id: 0, name: '全部' },
      { id: 1, name: '前端开发' },
      { id: 2, name: '后端开发' },
      { id: 3, name: '数据库' },
      { id: 4, name: '人工智能' },
    ]
  }
}

function handleSearch() {
  page.value = 1
  loadCourses()
}

function filterByCategory(catId: number) {
  selectedCategory.value = catId
  page.value = 1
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
  min-height: 200px;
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
