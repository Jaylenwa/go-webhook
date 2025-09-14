import React, { useState, useEffect, useCallback } from 'react';
import { 
  Table, 
  Button, 
  Space, 
  Modal, 
  Form, 
  Input, 
  message, 
  Popconfirm, 
  Card, 
  Typography, 
  Tag, 
  Switch, 
  Tooltip, 
  Spin, 
  Alert, 
  Select 
} from 'antd';
import { 
  PlusOutlined, 
  EditOutlined, 
  DeleteOutlined, 
  RobotOutlined, 
  CopyOutlined, 
  ReloadOutlined,
  LinkOutlined
} from '@ant-design/icons';
import { apiService } from '../services';
import { useTenant } from '../contexts/TenantContext';

const { Title } = Typography;
const { TextArea } = Input;
const { Option } = Select;

interface Bot {
  id: number;
  name: string;
  description: string;
  tenant_id: number;
  group_id: number;
  status: string;
  secret: string;
  token: string;
  webhook_url: string;
  created_at: string;
  updated_at: string;
}

interface Group {
  id: number;
  name: string;
}

interface BotFormData {
  name: string;
  description: string;
  group_id: number;
}

const BotList: React.FC = () => {
  const { currentTenant } = useTenant();
  const [bots, setBots] = useState<Bot[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingBot, setEditingBot] = useState<Bot | null>(null);
  const [form] = Form.useForm();
  const [error, setError] = useState<string | null>(null);

  // 获取机器人列表
  const fetchBots = useCallback(async () => {
    if (!currentTenant) {
      setError('当前租户信息不可用');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      const response = await apiService.get<any>(`/api/v1/bots/?tenant_id=${currentTenant.id}`);
      setBots(response.data?.bots || []);
    } catch (err) {
      console.error('Failed to fetch bots:', err);
      setError('获取机器人列表失败');
      message.error('获取机器人列表失败');
    } finally {
      setLoading(false);
    }
  }, [currentTenant]);

  // 获取群组列表
  const fetchGroups = useCallback(async () => {
    if (!currentTenant) return;

    try {
      const response = await apiService.get<any>(`/api/v1/groups/?tenant_id=${currentTenant.id}`);
      setGroups(response.data?.groups || []);
    } catch (err) {
      console.error('Failed to fetch groups:', err);
    }
  }, [currentTenant]);

  useEffect(() => {
    if (currentTenant) {
      fetchBots();
      fetchGroups();
    }
  }, [fetchBots, fetchGroups]);

  // 创建或更新机器人
  const handleSubmit = async (values: BotFormData) => {
    if (!currentTenant) {
      message.error('当前租户信息不可用');
      return;
    }

    try {
      if (editingBot) {
        // 更新机器人
        await apiService.put(`/api/v1/bots/${editingBot.id}`, {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('机器人更新成功');
      } else {
        // 创建机器人
        await apiService.post('/api/v1/bots/', {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('机器人创建成功');
      }
      
      setModalVisible(false);
      setEditingBot(null);
      form.resetFields();
      fetchBots();
    } catch (err) {
      console.error('Failed to save bot:', err);
      message.error('保存机器人失败');
    }
  };

  // 删除机器人
  const handleDelete = async (id: number) => {
    try {
      await apiService.delete(`/api/v1/bots/${id}`);
      message.success('机器人删除成功');
      fetchBots();
    } catch (err) {
      console.error('Failed to delete bot:', err);
      message.error('删除机器人失败');
    }
  };

  // 切换机器人状态
  const handleStatusChange = async (id: number, checked: boolean) => {
    try {
      await apiService.put(`/api/v1/bots/${id}`, {
        status: checked ? 'active' : 'inactive'
      });
      message.success('状态更新成功');
      fetchBots();
    } catch (err) {
      console.error('Failed to update bot status:', err);
      message.error('状态更新失败');
    }
  };

  // 重新生成密钥
  const handleRegenerateSecret = async (id: number) => {
    try {
      await apiService.post(`/api/v1/bots/${id}/regenerate-secret`);
      message.success('密钥重新生成成功');
      fetchBots();
    } catch (err) {
      console.error('Failed to regenerate secret:', err);
      message.error('密钥重新生成失败');
    }
  };

  // 重新生成Token
  const handleRegenerateToken = async (id: number) => {
    try {
      await apiService.post(`/api/v1/bots/${id}/regenerate-token`);
      message.success('Token重新生成成功');
      fetchBots();
    } catch (err) {
      console.error('Failed to regenerate token:', err);
      message.error('Token重新生成失败');
    }
  };

  // 复制到剪贴板
  const copyToClipboard = (text: string, type: string) => {
    navigator.clipboard.writeText(text).then(() => {
      message.success(`${type}已复制到剪贴板`);
    }).catch(() => {
      message.error('复制失败');
    });
  };

  // 打开编辑模态框
  const handleEdit = (bot: Bot) => {
    setEditingBot(bot);
    form.setFieldsValue({
      name: bot.name,
      description: bot.description,
      group_id: bot.group_id
    });
    setModalVisible(true);
  };

  // 打开创建模态框
  const handleCreate = () => {
    setEditingBot(null);
    form.resetFields();
    setModalVisible(true);
  };

  // 关闭模态框
  const handleCancel = () => {
    setModalVisible(false);
    setEditingBot(null);
    form.resetFields();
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
      title: '机器人名称',
      dataIndex: 'name',
      key: 'name',
      width: 150,
      render: (text: string) => <strong>{text}</strong>,
      ellipsis: true,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      width: 200,
      ellipsis: true,
      render: (text: string) => (
        <Tooltip title={text}>
          <span>{text}</span>
        </Tooltip>
      ),
    },
    {
      title: '所属群组',
      dataIndex: 'group_id',
      key: 'group_id',
      width: 120,
      render: (groupId: number) => {
        const group = groups.find(g => g.id === groupId);
        return group ? group.name : `群组ID: ${groupId}`;
      },
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status: string, record: Bot) => (
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <Switch
            checked={status === 'active'}
            onChange={(checked) => handleStatusChange(record.id, checked)}
            size="small"
          />
          <Tag color={status === 'active' ? 'success' : 'default'}>
            {status === 'active' ? '活跃' : '非活跃'}
          </Tag>
        </div>
      ),
    },
    {
      title: 'Webhook URL',
      dataIndex: 'webhook_url',
      key: 'webhook_url',
      width: 250,
      ellipsis: true,
      render: (url: string) => {
        if (!url) {
          return <Tag color="default">未设置</Tag>;
        }
        return (
          <Tooltip title={url}>
            <div style={{ 
              display: 'flex', 
              alignItems: 'center', 
              gap: '4px',
              maxWidth: '100%'
            }}>
              <LinkOutlined style={{ color: '#1890ff' }} />
              <span style={{ 
                wordBreak: 'break-all',
                color: '#1890ff',
                cursor: 'pointer'
              }}>
                {url}
              </span>
            </div>
          </Tooltip>
        );
      },
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 150,
      render: (date: string) => new Date(date).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      fixed: 'right' as const,
      render: (_: any, record: Bot) => (
        <Space size="small" wrap>
          <Tooltip title="编辑机器人">
            <Button
              type="text"
              size="small"
              icon={<EditOutlined />}
              onClick={() => handleEdit(record)}
              style={{ color: '#1890ff' }}
            />
          </Tooltip>
          <Tooltip title="重新生成密钥">
            <Button
              type="text"
              size="small"
              icon={<ReloadOutlined />}
              onClick={() => handleRegenerateSecret(record.id)}
              style={{ color: '#52c41a' }}
            />
          </Tooltip>
          <Tooltip title="重新生成Token">
            <Button
              type="text"
              size="small"
              icon={<ReloadOutlined />}
              onClick={() => handleRegenerateToken(record.id)}
              style={{ color: '#faad14' }}
            />
          </Tooltip>
          <Tooltip title="删除机器人">
            <Popconfirm
              title="确定要删除这个机器人吗？"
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
      <Card>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
          <Title level={3} style={{ margin: 0 }}>
            <RobotOutlined /> 机器人管理
          </Title>
          <Button 
            type="primary" 
            icon={<PlusOutlined />} 
            onClick={handleCreate}
          >
            创建机器人
          </Button>
        </div>

        {error && (
          <Alert
            message="加载失败"
            description={error}
            type="error"
            showIcon
            action={
              <Button size="small" onClick={fetchBots}>
                重试
              </Button>
            }
            style={{ marginBottom: '16px' }}
          />
        )}

        <Table
          columns={columns}
          dataSource={bots}
          rowKey="id"
          loading={loading}
          scroll={{ x: 1200 }}
          size="small"
          bordered
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
            pageSize: 10,
            pageSizeOptions: ['10', '20', '50'],
          }}
        />
      </Card>

      <Modal
        title={editingBot ? '编辑机器人' : '创建机器人'}
        open={modalVisible}
        onOk={() => form.submit()}
        onCancel={handleCancel}
        okText="保存"
        cancelText="取消"
        destroyOnHidden
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          <Form.Item
            name="name"
            label="机器人名称"
            rules={[
              { required: true, message: '请输入机器人名称' },
              { min: 2, max: 50, message: '机器人名称长度应在2-50个字符之间' }
            ]}
          >
            <Input placeholder="请输入机器人名称" />
          </Form.Item>
          
          <Form.Item
            name="description"
            label="描述"
            rules={[
              { max: 200, message: '描述长度不能超过200个字符' }
            ]}
          >
            <TextArea 
              placeholder="请输入机器人描述（可选）" 
              rows={3}
              maxLength={200}
              showCount
            />
          </Form.Item>

          <Form.Item
            name="group_id"
            label="所属群组"
            rules={[
              { required: true, message: '请选择所属群组' }
            ]}
          >
            <Select placeholder="请选择群组">
              {groups.map(group => (
                <Option key={group.id} value={group.id}>
                  {group.name}
                </Option>
              ))}
            </Select>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default BotList;
