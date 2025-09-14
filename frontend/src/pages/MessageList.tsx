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
  Select,
  DatePicker,
  Spin,
  Alert,
  Tooltip,
  Row,
  Col
} from 'antd';
import { 
  PlusOutlined, 
  EditOutlined, 
  DeleteOutlined, 
  MessageOutlined,
  SearchOutlined,
  EyeOutlined,
  TagOutlined,
  DownOutlined,
  TeamOutlined,
  CalendarOutlined
} from '@ant-design/icons';
import { apiService } from '../services';
import { useTenant } from '../contexts/TenantContext';
import dayjs from 'dayjs';

const { Title } = Typography;
const { TextArea } = Input;
const { Option } = Select;
const { RangePicker } = DatePicker;

interface Message {
  id: number;
  tenant_id: number;
  group_id: number;
  sender_type: string;
  msg_type: string;
  content: any;
  created_at: string;
  updated_at: string;
}

interface Group {
  id: number;
  name: string;
}

interface MessageFormData {
  group_id: number;
  sender_type: string;
  msg_type: string;
  content: string;
}

const MessageList: React.FC = () => {
  const { currentTenant } = useTenant();
  const [messages, setMessages] = useState<Message[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [viewModalVisible, setViewModalVisible] = useState(false);
  const [editingMessage, setEditingMessage] = useState<Message | null>(null);
  const [viewingMessage, setViewingMessage] = useState<Message | null>(null);
  const [form] = Form.useForm();
  const [error, setError] = useState<string | null>(null);
  const [searchForm] = Form.useForm();

  // 搜索参数
  const [searchParams, setSearchParams] = useState({
    keyword: '',
    msg_type: '',
    group_id: '',
    date_range: null as any,
  });

  // 自动搜索的防抖处理
  const [searchTimeout, setSearchTimeout] = useState<NodeJS.Timeout | null>(null);

  // 获取消息列表
  const fetchMessages = useCallback(async () => {
    if (!currentTenant) {
      setError('当前租户信息不可用');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      
      let url = `/api/v1/messages/?tenant_id=${currentTenant.id}`;
      const params = new URLSearchParams();
      
      if (searchParams.keyword) {
        params.append('keyword', searchParams.keyword);
      }
      if (searchParams.msg_type) {
        params.append('msg_type', searchParams.msg_type);
      }
      if (searchParams.group_id) {
        params.append('group_id', searchParams.group_id);
      }
      if (searchParams.date_range && searchParams.date_range.length === 2) {
        params.append('start_date', searchParams.date_range[0].format('YYYY-MM-DD'));
        params.append('end_date', searchParams.date_range[1].format('YYYY-MM-DD'));
      }
      
      if (params.toString()) {
        url += '&' + params.toString();
      }
      
      const response = await apiService.get<any>(url);
      setMessages(response.data?.messages || []);
    } catch (err) {
      console.error('Failed to fetch messages:', err);
      setError('获取消息列表失败');
      message.error('获取消息列表失败');
    } finally {
      setLoading(false);
    }
  }, [currentTenant, searchParams]);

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
      fetchMessages();
      fetchGroups();
    }
  }, [fetchMessages, fetchGroups]);

  // 创建或更新消息
  const handleSubmit = async (values: MessageFormData) => {
    if (!currentTenant) {
      message.error('当前租户信息不可用');
      return;
    }

    try {
      if (editingMessage) {
        // 更新消息
        await apiService.put(`/api/v1/messages/${editingMessage.id}`, {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('消息更新成功');
      } else {
        // 创建消息
        await apiService.post('/api/v1/messages/', {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('消息创建成功');
      }
      
      setModalVisible(false);
      setEditingMessage(null);
      form.resetFields();
      fetchMessages();
    } catch (err) {
      console.error('Failed to save message:', err);
      message.error('保存消息失败');
    }
  };

  // 删除消息
  const handleDelete = async (id: number) => {
    try {
      await apiService.delete(`/api/v1/messages/${id}`);
      message.success('消息删除成功');
      fetchMessages();
    } catch (err) {
      console.error('Failed to delete message:', err);
      message.error('删除消息失败');
    }
  };

  // 查看消息详情
  const handleView = (message: Message) => {
    setViewingMessage(message);
    setViewModalVisible(true);
  };

  // 自动搜索处理
  const handleAutoSearch = (values: any) => {
    // 清除之前的定时器
    if (searchTimeout) {
      clearTimeout(searchTimeout);
    }
    
    // 设置新的定时器，500ms后自动搜索
    const timeout = setTimeout(() => {
      setSearchParams({
        keyword: values.keyword || '',
        msg_type: values.msg_type || '',
        group_id: values.group_id || '',
        date_range: values.date_range || null,
      });
    }, 500);
    
    setSearchTimeout(timeout);
  };

  // 重置搜索
  const handleReset = () => {
    searchForm.resetFields();
    setSearchParams({
      keyword: '',
      msg_type: '',
      group_id: '',
      date_range: null,
    });
    // 重置后立即搜索
    fetchMessages();
  };

  // 打开编辑模态框
  const handleEdit = (message: Message) => {
    setEditingMessage(message);
    form.setFieldsValue({
      group_id: message.group_id,
      sender_type: message.sender_type,
      msg_type: message.msg_type,
      content: typeof message.content === 'string' ? message.content : JSON.stringify(message.content),
    });
    setModalVisible(true);
  };

  // 打开创建模态框
  const handleCreate = () => {
    setEditingMessage(null);
    form.resetFields();
    setModalVisible(true);
  };

  // 关闭模态框
  const handleCancel = () => {
    setModalVisible(false);
    setViewModalVisible(false);
    setEditingMessage(null);
    setViewingMessage(null);
    form.resetFields();
  };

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

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
      fixed: 'left' as const,
    },
    {
      title: '发送者类型',
      dataIndex: 'sender_type',
      key: 'sender_type',
      width: 120,
      render: (type: string) => (
        <Tag color={type === 'bot' ? 'blue' : 'green'}>
          {type === 'bot' ? '机器人' : '用户'}
        </Tag>
      ),
    },
    {
      title: '消息类型',
      dataIndex: 'msg_type',
      key: 'msg_type',
      width: 100,
      render: (type: string) => (
        <Tag color={getMessageTypeColor(type)}>
          {type}
        </Tag>
      ),
    },
    {
      title: '所属群组',
      dataIndex: 'group_id',
      key: 'group_id',
      width: 150,
      ellipsis: true,
      render: (groupId: number) => {
        const group = groups.find(g => g.id === groupId);
        return group ? group.name : `群组ID: ${groupId}`;
      },
    },
    {
      title: '内容预览',
      dataIndex: 'content',
      key: 'content',
      width: 300,
      ellipsis: true,
      render: (content: any) => {
        if (typeof content === 'string') {
          return (
            <Tooltip title={content}>
              <span>{content}</span>
            </Tooltip>
          );
        }
        if (content && typeof content === 'object') {
          const preview = content.text || JSON.stringify(content).substring(0, 50) + '...';
          return (
            <Tooltip title={JSON.stringify(content, null, 2)}>
              <span>{preview}</span>
            </Tooltip>
          );
        }
        return <Tag color="default">无内容</Tag>;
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
      width: 150,
      fixed: 'right' as const,
      render: (_: any, record: Message) => (
        <Space size="small" wrap>
          <Tooltip title="查看消息">
            <Button
              type="text"
              size="small"
              icon={<EyeOutlined />}
              onClick={() => handleView(record)}
              style={{ color: '#1890ff' }}
            />
          </Tooltip>
          <Tooltip title="编辑消息">
            <Button
              type="text"
              size="small"
              icon={<EditOutlined />}
              onClick={() => handleEdit(record)}
              style={{ color: '#52c41a' }}
            />
          </Tooltip>
          <Tooltip title="删除消息">
            <Popconfirm
              title="确定要删除这条消息吗？"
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
            <MessageOutlined /> 消息管理
          </Title>
          <Button 
            type="primary" 
            icon={<PlusOutlined />} 
            onClick={handleCreate}
          >
            创建消息
          </Button>
        </div>

        {/* 搜索表单 */}
        <Card 
          size="small" 
          style={{ 
            marginBottom: '16px',
            background: '#fafafa',
            border: '1px solid #e8e8e8',
            borderRadius: '8px'
          }}
        >
          <div style={{ 
            display: 'flex', 
            justifyContent: 'space-between', 
            alignItems: 'center', 
            marginBottom: '16px',
            padding: '8px 0',
            borderBottom: '1px solid #f0f0f0'
          }}>
            <div style={{ 
              display: 'flex', 
              alignItems: 'center' 
            }}>
              <SearchOutlined style={{ color: '#1890ff', marginRight: '8px', fontSize: '16px' }} />
              <span style={{ 
                color: '#262626', 
                fontWeight: 600, 
                fontSize: '14px' 
              }}>
                搜索条件
              </span>
            </div>
            <Button 
              onClick={handleReset}
              size="small"
              style={{
                borderRadius: '6px',
                padding: '0 16px',
                height: '28px',
                fontSize: '12px',
                fontWeight: 500,
                border: '1px solid #d9d9d9',
                color: '#595959',
                background: '#fff'
              }}
            >
              重置
            </Button>
          </div>
          
          <Form
            form={searchForm}
            layout="horizontal"
            onValuesChange={handleAutoSearch}
            style={{ marginBottom: 0 }}
            size="middle"
          >
            <Row gutter={[24, 16]} style={{ width: '100%' }}>
              <Col xs={24} sm={12} md={8} lg={6}>
                <Form.Item 
                  name="keyword" 
                  label={
                    <span style={{ 
                      color: '#595959', 
                      fontWeight: 500,
                      fontSize: '13px',
                      display: 'flex',
                      alignItems: 'center'
                    }}>
                      <SearchOutlined style={{ marginRight: '6px', fontSize: '14px' }} />
                      关键词
                    </span>
                  }
                  style={{ marginBottom: 0 }}
                >
                  <Input 
                    placeholder="搜索消息内容" 
                    style={{ 
                      width: '100%',
                      height: '36px',
                      borderRadius: '6px',
                      border: '1px solid #d9d9d9',
                      fontSize: '13px'
                    }}
                    prefix={<SearchOutlined style={{ color: '#bfbfbf', fontSize: '14px' }} />}
                  />
                </Form.Item>
              </Col>
              
              <Col xs={24} sm={12} md={8} lg={6}>
                <Form.Item 
                  name="msg_type" 
                  label={
                    <span style={{ 
                      color: '#595959', 
                      fontWeight: 500,
                      fontSize: '13px',
                      display: 'flex',
                      alignItems: 'center'
                    }}>
                      <TagOutlined style={{ marginRight: '6px', fontSize: '14px' }} />
                      消息类型
                    </span>
                  }
                  style={{ marginBottom: 0 }}
                >
                  <Select 
                    placeholder="选择消息类型" 
                    style={{ 
                      width: '100%',
                      height: '36px',
                      borderRadius: '6px',
                      fontSize: '13px'
                    }} 
                    allowClear
                    suffixIcon={<DownOutlined style={{ color: '#bfbfbf', fontSize: '12px' }} />}
                  >
                    <Option value="text">
                      <Tag color="blue" style={{ margin: 0, fontSize: '12px' }}>文本</Tag>
                    </Option>
                    <Option value="image">
                      <Tag color="green" style={{ margin: 0, fontSize: '12px' }}>图片</Tag>
                    </Option>
                    <Option value="file">
                      <Tag color="orange" style={{ margin: 0, fontSize: '12px' }}>文件</Tag>
                    </Option>
                    <Option value="alert">
                      <Tag color="red" style={{ margin: 0, fontSize: '12px' }}>告警</Tag>
                    </Option>
                    <Option value="warning">
                      <Tag color="yellow" style={{ margin: 0, fontSize: '12px' }}>警告</Tag>
                    </Option>
                  </Select>
                </Form.Item>
              </Col>
              
              <Col xs={24} sm={12} md={8} lg={6}>
                <Form.Item 
                  name="group_id" 
                  label={
                    <span style={{ 
                      color: '#595959', 
                      fontWeight: 500,
                      fontSize: '13px',
                      display: 'flex',
                      alignItems: 'center'
                    }}>
                      <TeamOutlined style={{ marginRight: '6px', fontSize: '14px' }} />
                      所属群组
                    </span>
                  }
                  style={{ marginBottom: 0 }}
                >
                  <Select 
                    placeholder="选择群组" 
                    style={{ 
                      width: '100%',
                      height: '36px',
                      borderRadius: '6px',
                      fontSize: '13px'
                    }} 
                    allowClear
                    suffixIcon={<DownOutlined style={{ color: '#bfbfbf', fontSize: '12px' }} />}
                  >
                    {groups.map(group => (
                      <Option key={group.id} value={group.id}>
                        <Tag color="green" style={{ margin: 0, fontSize: '12px' }}>{group.name}</Tag>
                      </Option>
                    ))}
                  </Select>
                </Form.Item>
              </Col>
              
              <Col xs={24} sm={12} md={8} lg={6}>
                <Form.Item 
                  name="date_range" 
                  label={
                    <span style={{ 
                      color: '#595959', 
                      fontWeight: 500,
                      fontSize: '13px',
                      display: 'flex', 
                      alignItems: 'center'
                    }}>
                      <CalendarOutlined style={{ marginRight: '6px', fontSize: '14px' }} />
                      日期范围
                    </span>
                  }
                  style={{ marginBottom: 0 }}
                >
                  <RangePicker 
                    style={{ 
                      width: '100%',
                      height: '36px',
                      borderRadius: '6px',
                      fontSize: '13px'
                    }}
                    placeholder={['开始日期', '结束日期']}
                  />
                </Form.Item>
              </Col>
            </Row>
            

          </Form>
        </Card>

        {error && (
          <Alert
            message="加载失败"
            description={error}
            type="error"
            showIcon
            action={
              <Button size="small" onClick={fetchMessages}>
                重试
              </Button>
            }
            style={{ marginBottom: '16px' }}
          />
        )}

        <Table
          columns={columns}
          dataSource={messages}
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

      {/* 创建/编辑模态框 */}
      <Modal
        title={editingMessage ? '编辑消息' : '创建消息'}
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

          <Form.Item
            name="sender_type"
            label="发送者类型"
            rules={[
              { required: true, message: '请选择发送者类型' }
            ]}
          >
            <Select placeholder="请选择发送者类型">
              <Option value="user">用户</Option>
              <Option value="bot">机器人</Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="msg_type"
            label="消息类型"
            rules={[
              { required: true, message: '请选择消息类型' }
            ]}
          >
            <Select placeholder="请选择消息类型">
              <Option value="text">文本</Option>
              <Option value="image">图片</Option>
              <Option value="file">文件</Option>
              <Option value="alert">告警</Option>
              <Option value="warning">警告</Option>
            </Select>
          </Form.Item>

          <Form.Item
            name="content"
            label="消息内容"
            rules={[
              { required: true, message: '请输入消息内容' }
            ]}
          >
            <TextArea 
              placeholder="请输入消息内容" 
              rows={4}
              maxLength={1000}
              showCount
            />
          </Form.Item>
        </Form>
      </Modal>

      {/* 查看消息详情模态框 */}
      <Modal
        title="消息详情"
        open={viewModalVisible}
        onCancel={handleCancel}
        footer={null}
        destroyOnHidden
        width={600}
      >
        {viewingMessage && (
          <div>
            <p><strong>ID:</strong> {viewingMessage.id}</p>
            <p><strong>发送者类型:</strong> 
              <Tag color={viewingMessage.sender_type === 'bot' ? 'blue' : 'green'} style={{ marginLeft: 8 }}>
                {viewingMessage.sender_type === 'bot' ? '机器人' : '用户'}
              </Tag>
            </p>
            <p><strong>消息类型:</strong> 
              <Tag color={getMessageTypeColor(viewingMessage.msg_type)} style={{ marginLeft: 8 }}>
                {viewingMessage.msg_type}
              </Tag>
            </p>
            <p><strong>所属群组:</strong> {
              groups.find(g => g.id === viewingMessage.group_id)?.name || `群组ID: ${viewingMessage.group_id}`
            }</p>
            <p><strong>创建时间:</strong> {new Date(viewingMessage.created_at).toLocaleString('zh-CN')}</p>
            <p><strong>更新时间:</strong> {new Date(viewingMessage.updated_at).toLocaleString('zh-CN')}</p>
            <p><strong>消息内容:</strong></p>
            <div style={{ 
              background: '#f5f5f5', 
              padding: '12px', 
              borderRadius: '4px',
              maxHeight: '200px',
              overflow: 'auto'
            }}>
              <pre style={{ margin: 0, whiteSpace: 'pre-wrap' }}>
                {typeof viewingMessage.content === 'string' 
                  ? viewingMessage.content 
                  : JSON.stringify(viewingMessage.content, null, 2)
                }
              </pre>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
};

export default MessageList;
