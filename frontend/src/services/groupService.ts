import { apiService } from './api';
import { Group, CreateGroupRequest, GroupMember, PaginatedResponse } from '../types';

export const groupService = {
  // 获取群组列表
  getGroups: async (tenantId: number, page: number = 1, pageSize: number = 10): Promise<PaginatedResponse<Group>> => {
    return apiService.get<PaginatedResponse<Group>>('/api/v1/groups', { 
      tenant_id: tenantId, 
      page, 
      page_size: pageSize 
    });
  },

  // 获取群组详情
  getGroup: async (id: number): Promise<Group> => {
    return apiService.get<Group>(`/api/v1/groups/${id}`);
  },

  // 创建群组
  createGroup: async (groupData: CreateGroupRequest): Promise<Group> => {
    return apiService.post<Group>('/api/v1/groups', groupData);
  },

  // 更新群组
  updateGroup: async (id: number, groupData: Partial<CreateGroupRequest>): Promise<Group> => {
    return apiService.put<Group>(`/api/v1/groups/${id}`, groupData);
  },

  // 删除群组
  deleteGroup: async (id: number): Promise<void> => {
    return apiService.delete(`/api/v1/groups/${id}`);
  },

  // 获取群组成员
  getGroupMembers: async (groupId: number): Promise<GroupMember[]> => {
    return apiService.get<GroupMember[]>(`/api/v1/groups/${groupId}/members`);
  },

  // 添加群组成员
  addGroupMember: async (groupId: number, memberData: {
    member_id: number;
    member_type: string;
    role: string;
  }): Promise<void> => {
    return apiService.post(`/api/v1/groups/${groupId}/members`, memberData);
  },

  // 移除群组成员
  removeGroupMember: async (groupId: number, memberId: number, memberType: string): Promise<void> => {
    return apiService.delete(`/api/v1/groups/${groupId}/members/${memberId}?member_type=${memberType}`);
  },

  // 更新成员角色
  updateMemberRole: async (groupId: number, memberId: number, role: string): Promise<void> => {
    return apiService.put(`/api/v1/groups/${groupId}/members/${memberId}/role`, { role });
  },
};
