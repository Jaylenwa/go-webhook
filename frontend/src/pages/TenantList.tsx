import React, { useState, useEffect } from 'react';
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
import { PlusOutlined, EditOutlined, DeleteOutlined, ReloadOutlined } from '@ant-design/icons';
import { apiService } from '../services';

const { Title } = Typography;
const { TextArea } = Input;

interface Tenant {
  id: number;
  name: string;
  created_at: string;
  updated_at: string;
  deleted_at: string | null;
}

interface TenantFormData {
  name: string;
}

const TenantList: React.FC = () => {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingTenant, setEditingTenant] = useState<Tenant | null>(null);
  const [form] = Form.useForm();
  const [error, setError] = useState<string | null>(null);

  // 获取租户列表
  const fetchTenants = async () => {
    try {
      setLoading(true);
      setError(null);
      const response = await apiService.get<any>('/api/v1/tenants/');
      setTenants(response.data?.tenants || []);
    } catch (err) {
      console.error('Failed to fetch tenants:', err);
      setError('获取租户列表失败');
      message.error('获取租户列表失败');
    } finally {
      setLoading(false);
    }
  };

  // 创建租户
  const createTenant = async (values: TenantFormData) => {
    try {
      await apiService.post<any>('/api/v1/tenants/', values);
      message.success('租户创建成功');
      setModalVisible(false);
      form.resetFields();
      fetchTenants();
    } catch (err) {
      console.error('Failed to create tenant:', err);
      message.error('创建租户失败');
    }
  };

  // 更新租户
  const updateTenant = async (values: TenantFormData) => {
    if (!editingTenant) return;
    
    try {
      await apiService.put<any>(`/api/v1/tenants/${editingTenant.id}`, values);
      message.success('租户更新成功');
      setModalVisible(false);
      setEditingTenant(null);
      form.resetFields();
      fetchTenants();
    } catch (err) {
      console.error('Failed to update tenant:', err);
      message.error('更新租户失败');
    }
  };

  // 删除租户
  const deleteTenant = async (id: number) => {
    try {
      await apiService.delete<any>(`/api/v1/tenants/${id}`);
      message.success('租户删除成功');
      fetchTenants();
    } catch (err) {
      console.error('Failed to delete tenant:', err);
      message.error('删除租户失败');
    }
  };

  // 打开创建模态框
  const showCreateModal = () => {
    setEditingTenant(null);
    setModalVisible(true);
    form.resetFields();
  };

  // 打开编辑模态框
  const showEditModal = (tenant: Tenant) => {
    setEditingTenant(tenant);
    setModalVisible(true);
    form.setFieldsValue({
      name: tenant.name,
    });
  };

  // 处理表单提交
  const handleSubmit = (values: TenantFormData) => {
    if (editingTenant) {
      updateTenant(values);
    } else {
      createTenant(values);
    }
  };

  useEffect(() => {
    fetchTenants();
  }, []);

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '租户名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '状态',
      key: 'status',
      render: (_: any, record: Tenant) => (
        <Tag color={record.deleted_at ? 'red' : 'green'}>
          {record.deleted_at ? '已删除' : '正常'}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text: string) => new Date(text).toLocaleString('zh-CN'),
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      key: 'updated_at',
      render: (text: string) => new Date(text).toLocaleString('zh-CN'),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: Tenant) => (
        <Space size="middle">
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => showEditModal(record)}
            disabled={!!record.deleted_at}
          >
            编辑
          </Button>
          <Popconfirm
            title="确定要删除这个租户吗？"
            onConfirm={() => deleteTenant(record.id)}
            okText="确定"
            cancelText="取消"
          >
            <Button
              type="link"
              danger
              icon={<DeleteOutlined />}
              disabled={!!record.deleted_at}
            >
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  if (error && !loading) {
    return (
      <div style={{ padding: '20px' }}>
        <Alert
          message="加载失败"
          description={error}
          type="error"
          showIcon
          action={
            <a onClick={fetchTenants} style={{ color: '#1890ff' }}>
              重试
            </a>
          }
        />
      </div>
    );
  }

  return (
    <div style={{ padding: '20px' }}>
      <Card>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '16px' }}>
          <Title level={3} style={{ margin: 0 }}>租户管理</Title>
          <Space>
            <Button
              icon={<ReloadOutlined />}
              onClick={fetchTenants}
              loading={loading}
            >
              刷新
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={showCreateModal}
            >
              新建租户
            </Button>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={tenants}
          rowKey="id"
          loading={loading}
          pagination={{
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total) => `共 ${total} 条记录`,
          }}
        />
      </Card>

      {/* 创建/编辑模态框 */}
      <Modal
        title={editingTenant ? '编辑租户' : '新建租户'}
        open={modalVisible}
        onCancel={() => {
          setModalVisible(false);
          setEditingTenant(null);
          form.resetFields();
        }}
        footer={null}
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
        >
          <Form.Item
            name="name"
            label="租户名称"
            rules={[
              { required: true, message: '请输入租户名称' },
              { min: 2, message: '租户名称至少2个字符' },
            ]}
          >
            <Input placeholder="请输入租户名称" />
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button
                onClick={() => {
                  setModalVisible(false);
                  setEditingTenant(null);
                  form.resetFields();
                }}
              >
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                {editingTenant ? '更新' : '创建'}
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
};

export default TenantList;
