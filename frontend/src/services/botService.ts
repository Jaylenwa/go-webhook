import { apiService } from './api';
import { Bot, CreateBotRequest, PaginatedResponse } from '../types';

export const botService = {
  // 获取机器人列表
  getBots: async (tenantId: number, page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Bot>> => {
    return apiService.get<PaginatedResponse<Bot>>('/api/v1/bots', { 
      tenant_id: tenantId, 
      page, 
      page_size: pageSize 
    });
  },

  // 获取机器人详情
  getBot: async (id: number): Promise<Bot> => {
    return apiService.get<Bot>(`/api/v1/bots/${id}`);
  },

  // 创建机器人
  createBot: async (botData: CreateBotRequest): Promise<Bot> => {
    return apiService.post<Bot>('/api/v1/bots', botData);
  },

  // 更新机器人
  updateBot: async (id: number, botData: Partial<CreateBotRequest>): Promise<Bot> => {
    return apiService.put<Bot>(`/api/v1/bots/${id}`, botData);
  },

  // 删除机器人
  deleteBot: async (id: number): Promise<void> => {
    return apiService.delete(`/api/v1/bots/${id}`);
  },

  // 重新生成 Secret
  regenerateSecret: async (id: number): Promise<Bot> => {
    return apiService.post<Bot>(`/api/v1/bots/${id}/regenerate-secret`);
  },

  // 重新生成 Token
  regenerateToken: async (id: number): Promise<Bot> => {
    return apiService.post<Bot>(`/api/v1/bots/${id}/regenerate-token`);
  },

  // 启用机器人
  enableBot: async (id: number): Promise<void> => {
    return apiService.post(`/api/v1/bots/${id}/enable`);
  },

  // 禁用机器人
  disableBot: async (id: number): Promise<void> => {
    return apiService.post(`/api/v1/bots/${id}/disable`);
  },

  // 根据群组获取机器人
  getBotsByGroup: async (groupId: number): Promise<Bot[]> => {
    return apiService.get<Bot[]>(`/api/v1/groups/${groupId}/bots`);
  },
};
