import { apiService } from './api';
import { Message, CreateMessageRequest, PaginatedResponse } from '../types';

export const messageService = {
  // 获取消息列表
  getMessages: async (groupId: number, page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Message>> => {
    return apiService.get<PaginatedResponse<Message>>('/api/v1/messages', { 
      group_id: groupId, 
      page, 
      page_size: pageSize 
    });
  },

  // 获取消息详情
  getMessage: async (id: number): Promise<Message> => {
    return apiService.get<Message>(`/api/v1/messages/${id}`);
  },

  // 创建消息
  createMessage: async (messageData: CreateMessageRequest): Promise<Message> => {
    return apiService.post<Message>('/api/v1/messages', messageData);
  },

  // 删除消息
  deleteMessage: async (id: number): Promise<void> => {
    return apiService.delete(`/api/v1/messages/${id}`);
  },

  // 搜索消息
  searchMessages: async (tenantId: number, query: string, page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Message>> => {
    return apiService.get<PaginatedResponse<Message>>('/api/v1/messages/search', { 
      tenant_id: tenantId, 
      q: query, 
      page, 
      page_size: pageSize 
    });
  },

  // 获取消息统计
  getMessageStats: async (tenantId: number): Promise<any> => {
    return apiService.get('/api/v1/messages/stats', { tenant_id: tenantId });
  },

  // 根据租户获取消息
  getMessagesByTenant: async (tenantId: number, page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Message>> => {
    return apiService.get<PaginatedResponse<Message>>('/api/v1/messages', { 
      tenant_id: tenantId, 
      page, 
      page_size: pageSize 
    });
  },
};
