import React, { useState, useEffect, useCallback } from 'react';
import { Card, Row, Col, Statistic, Typography, List, Avatar, Space, Tag, Spin, Alert, Button } from 'antd';
import {
  TeamOutlined,
  MessageOutlined,
  RobotOutlined,
  SettingOutlined,
  UserOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { apiService } from '../services';
import { useTenant } from '../contexts/TenantContext';

const { Title, Text } = Typography;

interface DashboardStats {
  totalTenants: number;
  totalGroups: number;
  totalBots: number;
  totalMessages: number;
  recentMessages: any[];
}

const Dashboard: React.FC = () => {
  const { currentTenant } = useTenant();
  const [stats, setStats] = useState<DashboardStats>({
    totalTenants: 0,
    totalGroups: 0,
    totalBots: 0,
    totalMessages: 0,
    recentMessages: [],
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 获取统计数据
  const fetchDashboardData = useCallback(async () => {
    if (!currentTenant) {
      setError('当前租户信息不可用');
      return;
    }

    try {
      setLoading(true);
      setError(null);

      // 并行获取所有数据，使用当前租户ID
      const [groupsRes, botsRes, messagesRes] = await Promise.all([
        apiService.get<any>(`/api/v1/groups/?tenant_id=${currentTenant.id}`),
        apiService.get<any>(`/api/v1/bots/?tenant_id=${currentTenant.id}`),
        apiService.get<any>(`/api/v1/messages/?tenant_id=${currentTenant.id}`),
      ]);

      setStats({
        totalTenants: 1, // 当前只有一个租户
        totalGroups: groupsRes.data?.pagination?.total || 0,
        totalBots: botsRes.data?.pagination?.total || 0,
        totalMessages: messagesRes.data?.pagination?.total || 0,
        recentMessages: messagesRes.data?.messages?.slice(0, 5) || [],
      });
    } catch (err) {
      console.error('Failed to fetch dashboard data:', err);
      setError('获取数据失败，请稍后重试');
    } finally {
      setLoading(false);
    }
  }, [currentTenant]);

  useEffect(() => {
    if (currentTenant) {
      fetchDashboardData();
    }
  }, [fetchDashboardData]);

  const getMessageTypeColor = (msgType: string) => {
    const colors: Record<string, string> = {
      text: 'blue',
      image: 'green',
      file: 'orange',
      alert: 'red',
      warning: 'yellow',
    };
    return colors[msgType] || 'default';
  };

  const formatTime = (timeString: string) => {
    const date = new Date(timeString);
    return date.toLocaleString('zh-CN');
  };

  if (loading) {
    return (
      <div style={{ textAlign: 'center', padding: '50px' }}>
        <Spin size="large" />
        <div style={{ marginTop: '20px' }}>加载中...</div>
      </div>
    );
  }

  return (
    <div style={{ padding: '20px' }}>
      <Title level={2}>系统仪表盘</Title>
      
      {currentTenant && (
        <Alert
          message="当前租户"
          description={`正在使用租户: ${currentTenant.name} (ID: ${currentTenant.id})`}
          type="success"
          showIcon
          style={{ marginBottom: '20px' }}
        />
      )}
      
      {error && (
        <Alert
          message="加载失败"
          description={error}
          type="error"
          showIcon
          action={
            <Button size="small" onClick={fetchDashboardData}>
              重试
            </Button>
          }
          style={{ marginBottom: '20px' }}
        />
      )}
      
      {/* 统计卡片 */}
      <Row gutter={[16, 16]} style={{ marginBottom: '20px' }}>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="总租户数"
              value={stats.totalTenants}
              prefix={<TeamOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="总群组数"
              value={stats.totalGroups}
              prefix={<MessageOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="总机器人数"
              value={stats.totalBots}
              prefix={<RobotOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={6}>
          <Card>
            <Statistic
              title="总消息数"
              value={stats.totalMessages}
              prefix={<MessageOutlined />}
            />
          </Card>
        </Col>
      </Row>

      {/* 最近消息列表 */}
      <Card title="最近消息" style={{ marginBottom: '20px' }}>
        <List
          itemLayout="horizontal"
          dataSource={stats.recentMessages}
          renderItem={item => (
            <List.Item>
              <List.Item.Meta
                avatar={<Avatar icon={item.sender_type === 'bot' ? <RobotOutlined /> : <UserOutlined />} />}
                title={
                  <Space>
                    <Text strong>{item.sender_type === 'bot' ? '机器人' : '用户'}</Text>
                    <Tag color={getMessageTypeColor(item.msg_type)}>{item.msg_type}</Tag>
                    <Text type="secondary" style={{ fontSize: '0.8em' }}>
                      <ClockCircleOutlined /> {formatTime(item.created_at)}
                    </Text>
                  </Space>
                }
                description={item.content?.text || '无内容'}
              />
            </List.Item>
          )}
        />
      </Card>

      {/* 快速操作和指南 */}
      <Card title="快速操作和指南">
        <Space direction="vertical">
          <Text>• 创建新租户</Text>
          <Text>• 管理群组和成员</Text>
          <Text>• 配置机器人和Webhook</Text>
          <Text>• 查看消息</Text>
          <Text>• 监控Webhook</Text>
          
          <Button 
            type="primary" 
            onClick={fetchDashboardData}
            style={{ marginTop: '16px' }}
          >
            刷新数据
          </Button>
        </Space>
      </Card>
    </div>
  );
};

export default Dashboard;
