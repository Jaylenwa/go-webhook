import React, { createContext, useContext, useState, useEffect, ReactNode } from 'react';
import { User } from '../types';
import { authService } from '../services';

interface AuthContextType {
  user: User | null;
  isAuthenticated: boolean;
  loading: boolean;
  login: (email: string, password: string) => Promise<void>;
  logout: () => void;
  refreshUser: () => Promise<void>;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

interface AuthProviderProps {
  children: ReactNode;
}

export const AuthProvider: React.FC<AuthProviderProps> = ({ children }) => {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(false); // 不需要预先检查

  // 完全移除自动检查认证状态的逻辑
  // 让后端API调用来决定用户是否已认证

  const login = async (email: string, password: string) => {
    try {
      console.log('AuthContext.login 开始...');
      const response = await authService.login({ email, password });
      console.log('后端返回:', response);
      
      // 保存token到localStorage
      localStorage.setItem('access_token', response.data.token);
      localStorage.setItem('user_info', JSON.stringify(response.data.user));
      console.log('Token 已保存到 localStorage');
      
      // 更新状态
      console.log('更新 user 状态:', response.data.user);
      setUser(response.data.user);
      console.log('user 状态已更新');
    } catch (error) {
      console.error('AuthContext.login 失败:', error);
      throw error;
    }
  };

  const logout = () => {
    authService.logout();
    setUser(null);
  };

  const refreshUser = async () => {
    try {
      // 调用后端API验证token并获取最新用户信息
      const userData = await authService.getCurrentUser();
      console.log('从后端获取到用户信息:', userData);
      setUser(userData);
      
      // 更新localStorage中的用户信息
      localStorage.setItem('user_info', JSON.stringify(userData));
    } catch (error) {
      console.error('Failed to refresh user:', error);
      // 如果API调用失败，说明token无效，清除用户状态
      logout();
      throw error; // 重新抛出错误，让调用者知道验证失败
    }
  };

  const value: AuthContextType = {
    user,
    isAuthenticated: !!user, // 只依赖user状态，不依赖localStorage
    loading,
    login,
    logout,
    refreshUser,
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};
