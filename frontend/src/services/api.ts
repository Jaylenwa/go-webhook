import axios, { AxiosInstance, AxiosResponse } from 'axios';
import { message } from 'antd';

// API 基础配置
const API_BASE_URL = 'http://localhost:8080';

// 创建 axios 实例
const api: AxiosInstance = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 请求拦截器
api.interceptors.request.use(
  (config) => {
    // 从 localStorage 获取 token
    const token = localStorage.getItem('access_token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器
api.interceptors.response.use(
  (response: AxiosResponse) => {
    return response;
  },
  (error) => {
    if (error.response) {
      const { status, data } = error.response;
      
      switch (status) {
        case 401:
          // 未授权，清除 token 并跳转到登录页
          console.log('API返回401，用户未认证，清除token');
          localStorage.removeItem('access_token');
          localStorage.removeItem('refresh_token');
          localStorage.removeItem('user_info');
          // 使用 window.location.href 确保页面刷新
          window.location.href = '/login';
          break;
        case 403:
          message.error('权限不足');
          break;
        case 404:
          message.error('请求的资源不存在');
          break;
        case 500:
          message.error('服务器内部错误');
          break;
        default:
          message.error(data?.message || '请求失败');
      }
    } else if (error.request) {
      message.error('网络错误，请检查网络连接');
    } else {
      message.error('请求配置错误');
    }
    
    return Promise.reject(error);
  }
);

// 通用 API 方法
export const apiService = {
  // GET 请求
  get: <T>(url: string, params?: any): Promise<T> => {
    return api.get(url, { params }).then(response => response.data);
  },

  // POST 请求
  post: <T>(url: string, data?: any): Promise<T> => {
    return api.post(url, data).then(response => response.data);
  },

  // PUT 请求
  put: <T>(url: string, data?: any): Promise<T> => {
    return api.put(url, data).then(response => response.data);
  },

  // DELETE 请求
  delete: <T>(url: string): Promise<T> => {
    return api.delete(url).then(response => response.data);
  },
};

export default api;
