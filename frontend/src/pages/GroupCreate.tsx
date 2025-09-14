import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Card,
  Form,
  Input,
  Button,
  Typography,
  Space,
  message,
  Select,
  Switch,
} from 'antd';
import { SaveOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import { groupService, tenantService } from '../services';
import { CreateGroupRequest, Tenant } from '../types';

const { Title } = Typography;
const { Option } = Select;
const { TextArea } = Input;

const GroupCreate: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [loading, setLoading] = React.useState(false);
  const [tenants, setTenants] = useState<Tenant[]>([]);

  useEffect(() => {
    fetchTenants();
  }, []);

  const fetchTenants = async () => {
    try {
      const response = await tenantService.getTenants(1, 1000);
      setTenants(response.data);
    } catch (error) {
      message.error('获取租户列表失败');
    }
  };

  const onFinish = async (values: CreateGroupRequest) => {
    try {
      setLoading(true);
      await groupService.createGroup(values);
      message.success('群组创建成功！');
      navigate('/groups');
    } catch (error) {
      message.error('群组创建失败，请重试');
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = () => {
    navigate('/groups');
  };

  return (
    <div>
      <Space style={{ marginBottom: 16 }}>
        <Button
          icon={<ArrowLeftOutlined />}
          onClick={handleCancel}
        >
          返回
        </Button>
        <Title level={2} style={{ margin: 0 }}>创建群组</Title>
      </Space>

      <Card style={{ maxWidth: 600 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          initialValues={{
            is_private: false,
            created_by: 1, // 默认值，实际应该从用户信息获取
          }}
        >
          <Form.Item
            name="tenant_id"
            label="所属租户"
            rules={[
              { required: true, message: '请选择所属租户' },
            ]}
          >
            <Select
              placeholder="请选择所属租户"
              size="large"
            >
              {tenants.map(tenant => (
                <Option key={tenant.id} value={tenant.id}>
                  {tenant.name}
                </Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item
            name="name"
            label="群组名称"
            rules={[
              { required: true, message: '请输入群组名称' },
              { min: 2, message: '群组名称至少2个字符' },
              { max: 128, message: '群组名称不能超过128个字符' },
            ]}
          >
            <Input
              placeholder="请输入群组名称"
              size="large"
            />
          </Form.Item>

          <Form.Item
            name="description"
            label="群组描述"
            rules={[
              { max: 500, message: '群组描述不能超过500个字符' },
            ]}
          >
            <TextArea
              placeholder="请输入群组描述（可选）"
              rows={4}
              size="large"
            />
          </Form.Item>

          <Form.Item
            name="is_private"
            label="是否私有"
            valuePropName="checked"
          >
            <Switch
              checkedChildren="私有"
              unCheckedChildren="公开"
            />
          </Form.Item>

          <Form.Item>
            <Space>
              <Button
                type="primary"
                htmlType="submit"
                loading={loading}
                icon={<SaveOutlined />}
                size="large"
              >
                创建群组
              </Button>
              <Button
                onClick={handleCancel}
                size="large"
              >
                取消
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  );
};

export default GroupCreate;
