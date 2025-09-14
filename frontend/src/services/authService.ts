import { apiService } from './api';
import { LoginRequest, LoginResponse, User } from '../types';

export const authService = {
  // 用户登录
  login: async (credentials: LoginRequest): Promise<LoginResponse> => {
    return apiService.post<LoginResponse>('/api/v1/auth/login', credentials);
  },

  // 用户注册
  register: async (userData: any): Promise<any> => {
    return apiService.post('/api/v1/auth/register', userData);
  },

  // 刷新令牌
  refreshToken: async (token: string): Promise<any> => {
    return apiService.post('/api/v1/auth/refresh', { token });
  },

  // 获取当前用户信息
  getCurrentUser: async (): Promise<User> => {
    return apiService.get<User>('/api/v1/users/profile');
  },

  // 退出登录
  logout: (): void => {
    localStorage.removeItem('access_token');
    localStorage.removeItem('refresh_token');
    localStorage.removeItem('user');
    window.location.href = '/login';
  },

  // 检查是否已登录
  isAuthenticated: (): boolean => {
    return !!localStorage.getItem('access_token');
  },

  // 获取访问令牌
  getAccessToken: (): string | null => {
    return localStorage.getItem('access_token');
  },

  // 设置访问令牌
  setAccessToken: (token: string): void => {
    localStorage.setItem('access_token', token);
  },

  // 设置刷新令牌
  setRefreshToken: (token: string): void => {
    localStorage.setItem('refresh_token', token);
  },
};
