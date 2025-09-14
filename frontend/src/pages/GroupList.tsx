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
  Spin,
  Alert,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined, TeamOutlined } from '@ant-design/icons';
import { apiService } from '../services';
import { useTenant } from '../contexts/TenantContext';

const { Title } = Typography;
const { TextArea } = Input;

interface Group {
  id: number;
  name: string;
  description: string;
  tenant_id: number;
  status: string;
  created_at: string;
  updated_at: string;
}

interface GroupFormData {
  name: string;
  description: string;
}

const GroupList: React.FC = () => {
  const { currentTenant } = useTenant();
  const [groups, setGroups] = useState<Group[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingGroup, setEditingGroup] = useState<Group | null>(null);
  const [form] = Form.useForm();
  const [error, setError] = useState<string | null>(null);

  // 获取群组列表
  const fetchGroups = useCallback(async () => {
    if (!currentTenant) {
      setError('当前租户信息不可用');
      return;
    }

    try {
      setLoading(true);
      setError(null);
      const response = await apiService.get<any>(`/api/v1/groups/?tenant_id=${currentTenant.id}`);
      setGroups(response.data?.groups || []);
    } catch (err) {
      console.error('Failed to fetch groups:', err);
      setError('获取群组列表失败');
      message.error('获取群组列表失败');
    } finally {
      setLoading(false);
    }
  }, [currentTenant]);

  useEffect(() => {
    if (currentTenant) {
      fetchGroups();
    }
  }, [fetchGroups]);

  // 创建或更新群组
  const handleSubmit = async (values: GroupFormData) => {
    if (!currentTenant) {
      message.error('当前租户信息不可用');
      return;
    }

    try {
      if (editingGroup) {
        // 更新群组
        await apiService.put(`/api/v1/groups/${editingGroup.id}`, {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('群组更新成功');
      } else {
        // 创建群组
        await apiService.post('/api/v1/groups/', {
          ...values,
          tenant_id: currentTenant.id
        });
        message.success('群组创建成功');
      }

      setModalVisible(false);
      setEditingGroup(null);
      form.resetFields();
      fetchGroups();
    } catch (err) {
      console.error('Failed to save group:', err);
      message.error('保存群组失败');
    }
  };

  // 删除群组
  const handleDelete = async (id: number) => {
    try {
      await apiService.delete(`/api/v1/groups/${id}`);
      message.success('群组删除成功');
      fetchGroups();
    } catch (err) {
      console.error('Failed to delete group:', err);
      message.error('删除群组失败');
    }
  };

  // 打开编辑模态框
  const handleEdit = (group: Group) => {
    setEditingGroup(group);
    form.setFieldsValue({
      name: group.name,
      description: group.description
    });
    setModalVisible(true);
  };

  // 打开创建模态框
  const handleCreate = () => {
    setEditingGroup(null);
    form.resetFields();
    setModalVisible(true);
  };

  // 关闭模态框
  const handleCancel = () => {
    setModalVisible(false);
    setEditingGroup(null);
    form.resetFields();
  };

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '群组名称',
      dataIndex: 'name',
      key: 'name',
      render: (text: string) => <strong>{text}</strong>,
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string) => (
        <Tag color={status === 'active' ? 'green' : 'red'}>
          {status === 'active' ? '活跃' : '非活跃'}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (date: string) => new Date(date).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      width: 200,
      render: (_: any, record: Group) => (
        <Space size="middle">
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除这个群组吗？"
            onConfirm={() => handleDelete(record.id)}
            okText="确定"
            cancelText="取消"
          >
            <Button type="link" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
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
            <TeamOutlined /> 群组管理
          </Title>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={handleCreate}
          >
            创建群组
          </Button>
        </div>

        {error && (
          <Alert
            message="加载失败"
            description={error}
            type="error"
            showIcon
            action={
              <Button size="small" onClick={fetchGroups}>
                重试
              </Button>
            }
            style={{ marginBottom: '16px' }}
          />
        )}

        <Table
          columns={columns}
          dataSource={groups}
          rowKey="id"
          loading={loading}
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
        title={editingGroup ? '编辑群组' : '创建群组'}
        open={modalVisible}
        onOk={() => form.submit()}
        onCancel={handleCancel}
        okText="保存"
        cancelText="取消"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          <Form.Item
            name="name"
            label="群组名称"
            rules={[
              { required: true, message: '请输入群组名称' },
              { min: 2, max: 50, message: '群组名称长度应在2-50个字符之间' }
            ]}
          >
            <Input placeholder="请输入群组名称" />
          </Form.Item>

          <Form.Item
            name="description"
            label="描述"
            rules={[
              { max: 200, message: '描述长度不能超过200个字符' }
            ]}
          >
            <TextArea
              placeholder="请输入群组描述（可选）"
              rows={3}
              maxLength={200}
              showCount
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default GroupList;
