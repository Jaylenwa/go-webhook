import React, { createContext, useContext, useState, useEffect, useCallback, ReactNode } from 'react';
import { message } from 'antd';
import { apiService } from '../services';

// 租户类型定义
export interface Tenant {
  id: number;
  name: string;
  description?: string;
  status: string;
  created_at: string;
  updated_at: string;
}

// 租户上下文类型
interface TenantContextType {
  currentTenant: Tenant | null;
  tenants: Tenant[];
  loading: boolean;
  error: string | null;
  setCurrentTenant: (tenant: Tenant) => void;
  refreshTenants: () => Promise<void>;
  switchTenant: (tenantId: number) => Promise<void>;
}

// 创建上下文
const TenantContext = createContext<TenantContextType | undefined>(undefined);

// 租户提供者组件
export const TenantProvider: React.FC<{ children: ReactNode }> = ({ children }) => {
  const [currentTenant, setCurrentTenant] = useState<Tenant | null>(null);
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // 获取租户列表
  const fetchTenants = useCallback(async () => {
    try {
      setError(null);
      const response = await apiService.get<any>('/api/v1/tenants/');
      const tenantList = response.data?.tenants || [];
      setTenants(tenantList);
      
      // 如果没有当前租户，自动选择第一个（但不显示消息）
      if (!currentTenant && tenantList.length > 0) {
        setCurrentTenant(tenantList[0]);
        console.log('自动选择租户:', tenantList[0].name);
      }
      
      return tenantList;
    } catch (err) {
      const errorMsg = '获取租户列表失败';
      console.error(errorMsg, err);
      setError(errorMsg);
      // 移除错误消息，避免干扰
      return [];
    } finally {
      // 确保loading状态被正确设置
      setLoading(false);
    }
  }, [currentTenant]);

  // 切换租户
  const switchTenant = async (tenantId: number) => {
    const tenant = tenants.find(t => t.id === tenantId);
    if (tenant) {
      setCurrentTenant(tenant);
      message.success(`已切换到租户: ${tenant.name}`);
    }
  };

  // 刷新租户列表
  const refreshTenants = async () => {
    await fetchTenants();
  };

  // 初始化时获取租户列表
  useEffect(() => {
    fetchTenants();
  }, []);

  const value: TenantContextType = {
    currentTenant,
    tenants,
    loading,
    error,
    setCurrentTenant,
    refreshTenants,
    switchTenant,
  };

  return (
    <TenantContext.Provider value={value}>
      {children}
    </TenantContext.Provider>
  );
};

// 使用租户上下文的Hook
export const useTenant = () => {
  const context = useContext(TenantContext);
  if (context === undefined) {
    throw new Error('useTenant must be used within a TenantProvider');
  }
  return context;
};
