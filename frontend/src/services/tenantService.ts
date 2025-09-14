import { apiService } from './api';
import { Tenant, CreateTenantRequest, PaginatedResponse } from '../types';

export const tenantService = {
  // 获取租户列表
  getTenants: async (page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Tenant>> => {
    return apiService.get<PaginatedResponse<Tenant>>('/api/v1/tenants', { page, page_size: pageSize });
  },

  // 获取租户详情
  getTenant: async (id: number): Promise<Tenant> => {
    return apiService.get<Tenant>(`/api/v1/tenants/${id}`);
  },

  // 创建租户
  createTenant: async (tenantData: CreateTenantRequest): Promise<Tenant> => {
    return apiService.post<Tenant>('/api/v1/tenants', tenantData);
  },

  // 更新租户
  updateTenant: async (id: number, tenantData: Partial<CreateTenantRequest>): Promise<Tenant> => {
    return apiService.put<Tenant>(`/api/v1/tenants/${id}`, tenantData);
  },

  // 删除租户
  deleteTenant: async (id: number): Promise<void> => {
    return apiService.delete(`/api/v1/tenants/${id}`);
  },

  // 获取租户统计
  getTenantStats: async (id: number): Promise<any> => {
    return apiService.get(`/api/v1/tenants/${id}/stats`);
  },
};
