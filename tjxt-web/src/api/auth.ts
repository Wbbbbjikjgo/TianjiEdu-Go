import request from '@/utils/request'

export interface LoginParams {
  cellPhone: string
  password: string
}

export interface LoginResult {
  token: string
  user: UserInfo
}

export interface UserInfo {
  id: number
  username: string
  nickname: string
  avatar: string
  cellPhone: string
}

// 登录
export function login(data: LoginParams): Promise<LoginResult> {
  return request.post<LoginResult>('/auth/login', data)
}

// 获取当前用户信息
export function getUserInfo(): Promise<UserInfo> {
  return request.get<UserInfo>('/user/me')
}

// 退出登录
export function logout() {
  localStorage.removeItem('token')
  localStorage.removeItem('userInfo')
}
