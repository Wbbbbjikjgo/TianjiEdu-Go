import request from '@/utils/request'
import type { PageDTO } from '@/utils/request'

// 课程相关接口
export interface Course {
  id: number
  name: string
  courseType: number
  coverUrl: string
  firstCateId: number
  secondCateId: number
  thirdCateId: number
  free: number
  price: number
  status: number
  score: number
  sectionNum: number
  mediaDuration: number
}

export interface Category {
  id: number
  name: string
  parentId: number
  level: number
  priority: number
  status: number
}

// 获取课程详情
export function getCourseDetail(id: number): Promise<Course> {
  return request.get(`/course/base/${id}`)
}

// 课程分页查询
export function getCoursePage(params: { page: number; pageSize: number; keyword?: string }): Promise<PageDTO<Course>> {
  return request.get('/course/page', params)
}

// 获取课程目录
export function getCourseCatalogs(id: number): Promise<any[]> {
  return request.get(`/course/catalogs/${id}`)
}

// 获取分类列表
export function getCategories(parentId?: number): Promise<Category[]> {
  return request.get('/course/categories', { parentId })
}

// 获取所有分类（树形）
export function getAllCategories(): Promise<Category[]> {
  return request.get('/course/categories/all')
}
