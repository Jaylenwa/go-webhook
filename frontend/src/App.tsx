import React, { useState } from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate, useLocation, useNavigate } from 'react-router-dom';
import { Layout, Menu, Select, Spin, Alert, Button, Dropdown, Space, Avatar } from 'antd';
import {
  DashboardOutlined,
  TeamOutlined,
  MessageOutlined,
  RobotOutlined,
  SettingOutlined,
  LoginOutlined,
  SwapOutlined,
  UserOutlined,
  LogoutOutlined,
  ApiOutlined,
} from '@ant-design/icons';
import Dashboard from './pages/Dashboard';
import TenantList from './pages/TenantList';
import GroupList from './pages/GroupList';
import BotList from './pages/BotList';
import MessageList from './pages/MessageList';
import WebhookList from './pages/WebhookList';
import Login from './pages/Login';
import Register from './pages/Register';
import ProtectedRoute from './components/ProtectedRoute';
import { TenantProvider, useTenant } from './contexts/TenantContext';
import { AuthProvider, useAuth } from './contexts/AuthContext';

const { Header, Sider, Content } = Layout;
const { Option } = Select;

// 菜单配置
const menuItems = [
  {
    key: 'dashboard',
    icon: <DashboardOutlined />,
    label: '仪表盘',
    path: '/dashboard',
  },
  {
    key: 'tenants',
    icon: <TeamOutlined />,
    label: '租户管理',
    path: '/tenants',
  },
  {
    key: 'groups',
    icon: <MessageOutlined />,
    label: '群组管理',
    path: '/groups',
  },
  {
    key: 'bots',
    icon: <RobotOutlined />,
    label: '机器人管理',
    path: '/bots',
  },
  {
    key: 'messages',
    icon: <MessageOutlined />,
    label: '消息管理',
    path: '/messages',
  },
  {
    key: 'webhooks',
    icon: <ApiOutlined />,
    label: 'Webhook管理',
    path: '/webhooks',
  },
];

// 用户菜单组件
const UserMenu: React.FC = () => {
  const { user, logout } = useAuth();

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人资料',
    },
    {
      type: 'divider' as const,
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: logout,
    },
  ];

  return (
    <Dropdown
      menu={{ items: userMenuItems }}
      placement="bottomRight"
      trigger={['click']}
    >
      <Space style={{ cursor: 'pointer' }}>
        <Avatar icon={<UserOutlined />} />
        <span>{user?.name || '用户'}</span>
      </Space>
    </Dropdown>
  );
};

// 租户选择器组件
const TenantSelector: React.FC = () => {
  const { currentTenant, tenants, loading, switchTenant, refreshTenants } = useTenant();
  const [isRefreshing, setIsRefreshing] = useState(false);

  // 处理租户切换
  const handleTenantChange = (tenantId: number) => {
    switchTenant(tenantId);
  };

  // 安全地刷新租户列表
  const handleRefresh = async () => {
    if (isRefreshing) return;
    
    try {
      setIsRefreshing(true);
      await refreshTenants();
    } catch (error) {
      console.error('Failed to refresh tenants:', error);
    } finally {
      setIsRefreshing(false);
    }
  };

  // 处理下拉框打开
  const handleDropdownVisibleChange = (open: boolean) => {
    if (open && !isRefreshing) {
      // 使用 requestAnimationFrame 确保在下一帧执行
      requestAnimationFrame(() => {
        handleRefresh();
      });
    }
  };

  if (loading) {
    return <Spin size="small" />;
  }

  if (tenants.length === 0) {
    return <Alert message="暂无租户" type="warning" showIcon />;
  }

  return (
    <div onClick={(e) => e.stopPropagation()}>
      <Select
        value={currentTenant?.id}
        onChange={handleTenantChange}
        onOpenChange={handleDropdownVisibleChange}
        style={{ width: 200 }}
        placeholder="选择租户"
        suffixIcon={<SwapOutlined />}
        styles={{ popup: { root: { zIndex: 1000 } } }}
        notFoundContent="暂无租户"
        allowClear={false}
        loading={isRefreshing}
      >
        {tenants.map(tenant => (
          <Option key={tenant.id} value={tenant.id}>
            {tenant.name}
          </Option>
        ))}
      </Select>
    </div>
  );
};

// 应用路由组件
const AppRoutes: React.FC = () => {
  const { isAuthenticated, user } = useAuth();
  const location = useLocation();
  
  console.log('AppRoutes 渲染 - 当前路径:', location.pathname, '认证状态:', isAuthenticated, '用户:', user);
  
  return (
    <Routes>
      {/* 认证相关路由 - 不需要认证 */}
      <Route path="/login" element={
        isAuthenticated ? <Navigate to="/dashboard" replace /> : <Login />
      } />
      <Route path="/register" element={
        isAuthenticated ? <Navigate to="/login" replace /> : <Register />
      } />
      
      {/* 业务路由 - 让后端API来决定认证状态 */}
      <Route path="/dashboard" element={<MainLayout />} />
      <Route path="/tenants" element={<MainLayout />} />
      <Route path="/groups" element={<MainLayout />} />
      <Route path="/bots" element={<MainLayout />} />
      <Route path="/messages" element={<MainLayout />} />
      <Route path="/webhooks" element={<MainLayout />} />
      
      {/* 根路径显示仪表盘 */}
      <Route path="/" element={<MainLayout />} />
      {/* 未匹配路径显示仪表盘 */}
      <Route path="/" element={<MainLayout />} />
      {/* 未匹配路径显示仪表盘 */}
      <Route path="*" element={<MainLayout />} />
    </Routes>
  );
};

// 主布局组件
const MainLayout: React.FC = () => {
  const [collapsed, setCollapsed] = React.useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { currentTenant, loading, error } = useTenant();
  
  // 移除认证检查，让后端API来决定
  
  // 根据当前路径确定选中的菜单项
  const getSelectedKey = () => {
    const currentPath = location.pathname;
    const menuItem = menuItems.find(item => item.path === currentPath);
    return menuItem ? menuItem.key : 'dashboard';
  };

  const handleMenuClick = ({ key }: { key: string }) => {
    const menuItem = menuItems.find(item => item.key === key);
    if (menuItem) {
      navigate(menuItem.path);
    }
  };

  // 如果租户数据还在加载中，显示加载状态
  if (loading) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '100vh',
        flexDirection: 'column',
        gap: '16px'
      }}>
        <Spin size="large" />
        <div>正在加载租户信息...</div>
      </div>
    );
  }

  // 如果没有租户，显示提示
  if (!currentTenant) {
    return (
      <div style={{ 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center', 
        height: '100vh',
        flexDirection: 'column',
        gap: '16px'
      }}>
        <Alert
          message="系统初始化失败"
          description="无法获取租户信息，请检查系统配置"
          type="error"
          showIcon
          style={{ maxWidth: '500px' }}
        />
      </div>
    );
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider 
        collapsible 
        collapsed={collapsed} 
        onCollapse={setCollapsed}
        theme="dark"
        style={{
          height: '100vh',
          position: 'fixed',
          left: 0,
          top: 0,
          bottom: 0,
          zIndex: 1000
        }}
      >
        <div style={{ 
          height: 32, 
          margin: 16, 
          background: 'rgba(255, 255, 255, 0.2)',
          borderRadius: 6,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          color: 'white',
          fontSize: '16px',
          fontWeight: 'bold'
        }}>
          {collapsed ? 'GW' : 'Go Webhook'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[getSelectedKey()]}
          items={menuItems}
          onClick={handleMenuClick}
        />
      </Sider>
      <Layout>
        <Header style={{ 
          padding: '0 16px', 
          marginLeft: collapsed ? '88px' : '216px',
          background: '#fff', 
          borderBottom: '1px solid #f0f0f0',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          transition: 'margin-left 0.2s'
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
            <h2 style={{ margin: 0, color: '#1890ff' }}>
              {menuItems.find(item => item.key === getSelectedKey())?.label || '管理系统'}
            </h2>
            {currentTenant && (
              <span style={{ color: '#666', fontSize: '14px' }}>
                当前租户: {currentTenant.name}
              </span>
            )}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
            <TenantSelector />
            <UserMenu />
          </div>
        </Header>
        <Content style={{ 
          margin: '16px', 
          marginLeft: collapsed ? '88px' : '216px',
          padding: '24px', 
          background: '#fff', 
          borderRadius: '6px',
          minHeight: 'calc(100vh - 120px)',
          transition: 'margin-left 0.2s'
        }}>
          {error && (
            <Alert
              message="租户信息错误"
              description={error}
              type="error"
              showIcon
              style={{ marginBottom: '16px' }}
            />
          )}
          {/* 根据当前路径渲染对应的页面组件 */}
          {(() => {
            const currentPath = location.pathname;
            console.log('MainLayout 当前路径:', currentPath);
            
            switch (currentPath) {
              case '/dashboard':
                console.log('渲染仪表盘页面');
                return <Dashboard />;
              case '/tenants':
                console.log('渲染租户管理页面');
                return <TenantList />;
              case '/groups':
                console.log('渲染群组管理页面');
                return <GroupList />;
              case '/bots':
                console.log('渲染机器人管理页面');
                return <BotList />;
              case '/messages':
                console.log('渲染消息管理页面');
                return <MessageList />;
              case '/webhooks':
                console.log('渲染Webhook管理页面');
                return <WebhookList />;
              case '/':
                console.log('根路径，渲染仪表盘页面');
                return <Dashboard />;
              default:
                console.log('未匹配的路径，显示仪表盘');
                return <Dashboard />;
            }
          })()}
        </Content>
      </Layout>
    </Layout>
  );
};

// 根组件
const App: React.FC = () => {
  return (
    <Router>
      <AuthProvider>
        <TenantProvider>
          <AppRoutes />
        </TenantProvider>
      </AuthProvider>
    </Router>
  );
};

export default App;
