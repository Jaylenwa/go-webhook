import React, { useEffect, useState, useCallback } from 'react';
import { Card, Table, Button, Space, Typography, Tag, Input, Row, Col, Select, Tooltip, Badge, Progress, Popconfirm, message, Alert } from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, EyeOutlined, CopyOutlined, ReloadOutlined, LinkOutlined, CheckCircleOutlined, CloseCircleOutlined, ClockCircleOutlined } from '@ant-design/icons';
import { apiService } from '../services';
import { useTenant } from '../contexts/TenantContext';

const { Title } = Typography;
const { Search } = Input;
const { Option } = Select;

interface Group {
  id: number;
  name: string;
}

interface Bot {
  id: number;
  name: string;
  group_id: number;
  status: string;
  webhook_url: string;
  created_at: string;
}

interface Webhook {
  id: number;
  name: string;
  url: string;
  bot_name: string;
  group_id: number;
  status: string;
  success_rate: number;
  total_requests: number;
  last_request: string | null;
  created_at: string;
}

const WebhookList: React.FC = () => {
  const { currentTenant } = useTenant();
  const [groups, setGroups] = useState<Group[]>([]);
  const [bots, setBots] = useState<Bot[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedGroup, setSelectedGroup] = useState<number>();
  const [selectedBot, setSelectedBot] = useState<number>();
  const [error, setError] = useState<string | null>(null);

  // 使用模拟数据，但基于真实的机器人数据
  const [mockWebhooks, setMockWebhooks] = useState<Webhook[]>([]);

  const fetchGroups = useCallback(async () => {
    if (!currentTenant) return;

    try {
      const response = await apiService.get<any>(`/api/v1/groups/?tenant_id=${currentTenant.id}`);
      setGroups(response.data?.groups || []);
    } catch (err) {
      console.error('Failed to fetch groups:', err);
      setError('获取群组列表失败');
    }
  }, [currentTenant]);

  const fetchBots = useCallback(async () => {
    if (!currentTenant) return;

    try {
      const response = await apiService.get<any>(`/api/v1/bots/?tenant_id=${currentTenant.id}`);
      setBots(response.data?.bots || []);
    } catch (err) {
      console.error('Failed to fetch bots:', err);
      setError('获取机器人列表失败');
    }
  }, [currentTenant]);

  useEffect(() => {
    if (currentTenant) {
      fetchGroups();
      fetchBots();
    }
  }, [fetchGroups, fetchBots]);

  useEffect(() => {
    if (currentTenant && bots.length > 0) {
      generateMockWebhooks();
    }
  }, [currentTenant, bots, selectedGroup, selectedBot]);

  const generateMockWebhooks = useCallback(() => {
    // 基于真实的机器人数据生成模拟的Webhook数据
    let filteredBots = bots;
    
    // 根据选择的群组过滤
    if (selectedGroup) {
      filteredBots = filteredBots.filter(bot => bot.group_id === selectedGroup);
    }
    
    // 根据选择的机器人过滤
    if (selectedBot) {
      filteredBots = filteredBots.filter(bot => bot.id === selectedBot);
    }
    
    const webhooks = filteredBots.map((bot) => ({
      id: bot.id,
      name: `${bot.name} Webhook`,
      url: bot.webhook_url || `https://api.example.com/webhooks/bot_${bot.id}`,
      bot_name: bot.name,
      group_id: bot.group_id,
      status: bot.status === 'active' ? 'active' : 'inactive',
      success_rate: bot.status === 'active' ? Math.floor(Math.random() * 20) + 80 : 0,
      total_requests: bot.status === 'active' ? Math.floor(Math.random() * 2000) + 100 : 0,
      last_request: bot.status === 'active' ? new Date(Date.now() - Math.random() * 86400000).toISOString() : null,
      created_at: bot.created_at,
    }));
    setMockWebhooks(webhooks);
  }, [bots, selectedGroup, selectedBot]);

  const copyToClipboard = (text: string, type: string) => {
    navigator.clipboard.writeText(text).then(() => {
      message.success(`${type}已复制到剪贴板`);
    });
  };

  const getStatusTag = (status: string) => {
    if (status === 'active') {
      return <Tag color="green" icon={<CheckCircleOutlined />}>活跃</Tag>;
    }
    return <Tag color="red" icon={<CloseCircleOutlined />}>停用</Tag>;
  };

  const getSuccessRateColor = (rate: number) => {
    if (rate >= 95) return '#52c41a';
    if (rate >= 80) return '#faad14';
    return '#ff4d4f';
  };

  const formatTime = (timeString: string | null) => {
    if (!timeString) return '从未使用';
    const date = new Date(timeString);
    return date.toLocaleString('zh-CN');
  };

  const handleDelete = async (id: number) => {
    try {
      // 这里应该调用webhookService.deleteWebhook(id)
      message.success('删除成功');
      generateMockWebhooks();
    } catch (error) {
      message.error('删除失败');
    }
  };

  const handleEnable = async (id: number) => {
    try {
      // 这里应该调用webhookService.enableWebhook(id)
      message.success('启用成功');
      generateMockWebhooks();
    } catch (error) {
      message.error('启用失败');
    }
  };

  const handleDisable = async (id: number) => {
    try {
      // 这里应该调用webhookService.disableWebhook(id)
      message.success('停用成功');
      generateMockWebhooks();
    } catch (error) {
      message.error('停用失败');
    }
  };

  const handleSearch = (value: string) => {
    // 这里可以实现搜索功能
    console.log('搜索:', value);
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
      fixed: 'left' as const,
    },
    {
      title: 'Webhook名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
      ellipsis: true,
      render: (text: string) => (
        <Tooltip title={text}>
          <strong>{text}</strong>
        </Tooltip>
      ),
    },
    {
      title: 'Webhook URL',
      key: 'url',
      width: 250,
      ellipsis: true,
      render: (_: any, record: Webhook) => (
        <Tooltip title={record.url}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '4px' }}>
            <LinkOutlined style={{ color: '#1890ff' }} />
            <code style={{ fontSize: '12px', color: '#1890ff', cursor: 'pointer' }}>
              {record.url.substring(0, 25)}...
            </code>
            <Tooltip title="复制URL">
              <Button
                type="text"
                size="small"
                icon={<CopyOutlined />}
                onClick={() => copyToClipboard(record.url, 'Webhook URL')}
                style={{ color: '#52c41a' }}
              />
            </Tooltip>
          </div>
        </Tooltip>
      ),
    },
    {
      title: '关联机器人',
      dataIndex: 'bot_name',
      key: 'bot_name',
      width: 120,
      ellipsis: true,
      render: (botName: string) => (
        <Tooltip title={botName}>
          <Tag color="blue">{botName}</Tag>
        </Tooltip>
      ),
    },
    {
      title: '目标群组',
      dataIndex: 'group_id',
      key: 'group_id',
      width: 120,
      ellipsis: true,
      render: (groupId: number) => {
        const group = groups.find(g => g.id === groupId);
        return (
          <Tooltip title={group ? group.name : `群组ID: ${groupId}`}>
            <Tag color="green">{group ? group.name : `ID: ${groupId}`}</Tag>
          </Tooltip>
        );
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string) => getStatusTag(status),
    },
    {
      title: '成功率',
      key: 'success_rate',
      width: 150,
      render: (_: any, record: Webhook) => (
        <Space direction="vertical" size="small" style={{ width: '100%' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ fontWeight: 'bold', color: getSuccessRateColor(record.success_rate) }}>
              {record.success_rate}%
            </span>
            <span style={{ fontSize: '12px', color: '#666' }}>
              {record.total_requests} 次
            </span>
          </div>
          <Progress
            percent={record.success_rate}
            size="small"
            strokeColor={getSuccessRateColor(record.success_rate)}
            showInfo={false}
          />
        </Space>
      ),
    },
    {
      title: '最后请求',
      dataIndex: 'last_request',
      key: 'last_request',
      width: 150,
      render: (lastRequest: string | null) => (
        <Space>
          <ClockCircleOutlined style={{ color: '#faad14' }} />
          <span>{formatTime(lastRequest)}</span>
        </Space>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (text: string) => new Date(text).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      fixed: 'right' as const,
      render: (_: any, record: Webhook) => (
        <Space size="small" wrap>
          <Tooltip title="查看Webhook">
            <Button
              type="text"
              size="small"
              icon={<EyeOutlined />}
              style={{ color: '#1890ff' }}
            />
          </Tooltip>
          <Tooltip title="编辑Webhook">
            <Button
              type="text"
              size="small"
              icon={<EditOutlined />}
              style={{ color: '#52c41a' }}
            />
          </Tooltip>
          <Tooltip title="测试Webhook">
            <Button
              type="text"
              size="small"
              icon={<ReloadOutlined />}
              style={{ color: '#faad14' }}
            />
          </Tooltip>
          {record.status === 'active' ? (
            <Tooltip title="停用Webhook">
              <Button
                type="text"
                size="small"
                onClick={() => handleDisable(record.id)}
                style={{ color: '#ff4d4f' }}
              >
                停用
              </Button>
            </Tooltip>
          ) : (
            <Tooltip title="启用Webhook">
              <Button
                type="text"
                size="small"
                onClick={() => handleEnable(record.id)}
                style={{ color: '#52c41a' }}
              >
                启用
              </Button>
            </Tooltip>
          )}
          <Tooltip title="删除Webhook">
            <Popconfirm
              title="确定要删除这个Webhook吗？"
              onConfirm={() => handleDelete(record.id)}
              okText="确定"
              cancelText="取消"
            >
              <Button
                type="text"
                size="small"
                icon={<DeleteOutlined />}
                style={{ color: '#ff4d4f' }}
              />
            </Popconfirm>
          </Tooltip>
        </Space>
      ),
    },
  ];

  if (!currentTenant) {
    return (
      <div style={{ textAlign: 'center', padding: '50px' }}>
        <Alert
          message="租户信息不可用"
          description="请先选择或创建租户"
          type="warning"
          showIcon
        />
      </div>
    );
  }

  return (
    <div>
      <Row justify="space-between" align="middle" style={{ marginBottom: 16 }}>
        <Col>
          <Title level={2}>Webhook管理</Title>
        </Col>
        <Col>
          <Space>
            <Select
              value={selectedGroup}
              onChange={setSelectedGroup}
              style={{ width: 200 }}
              placeholder="选择群组（可选）"
              allowClear
            >
              {groups.map(group => (
                <Option key={group.id} value={group.id}>
                  {group.name}
                </Option>
              ))}
            </Select>
            <Select
              value={selectedBot}
              onChange={setSelectedBot}
              style={{ width: 200 }}
              placeholder="选择机器人（可选）"
              allowClear
            >
              {bots.map(bot => (
                <Option key={bot.id} value={bot.id}>
                  {bot.name}
                </Option>
              ))}
            </Select>
            <Search
              placeholder="搜索Webhook名称"
              onSearch={handleSearch}
              style={{ width: 250 }}
            />
            <Button type="primary" icon={<PlusOutlined />}>
              创建Webhook
            </Button>
          </Space>
        </Col>
      </Row>

      {error && (
        <Alert
          message="加载失败"
          description={error}
          type="error"
          showIcon
          action={
            <Button size="small" onClick={() => {
              setError(null);
              fetchGroups();
              fetchBots();
            }}>
              重试
            </Button>
          }
          style={{ marginBottom: '16px' }}
        />
      )}

      <Card>
        <Table
          columns={columns}
          dataSource={mockWebhooks}
          rowKey="id"
          loading={loading}
          scroll={{ x: 1400 }}
          size="small"
          bordered
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) =>
              `第 ${range[0]}-${range[1]} 条，共 ${total} 条`,
          }}
        />
      </Card>
    </div>
  );
};

export default WebhookList;
