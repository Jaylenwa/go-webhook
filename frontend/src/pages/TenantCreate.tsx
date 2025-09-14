import React from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Card,
  Form,
  Input,
  Button,
  Typography,
  Space,
  message,
} from 'antd';
import { SaveOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import { tenantService } from '../services';
import { CreateTenantRequest } from '../types';

const { Title } = Typography;

const TenantCreate: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [loading, setLoading] = React.useState(false);

  const onFinish = async (values: CreateTenantRequest) => {
    try {
      setLoading(true);
      await tenantService.createTenant(values);
      message.success('租户创建成功！');
      navigate('/tenants');
    } catch (error) {
      message.error('租户创建失败，请重试');
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = () => {
    navigate('/tenants');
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
        <Title level={2} style={{ margin: 0 }}>创建租户</Title>
      </Space>

      <Card style={{ maxWidth: 600 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          initialValues={{}}
        >
          <Form.Item
            name="name"
            label="租户名称"
            rules={[
              { required: true, message: '请输入租户名称' },
              { min: 2, message: '租户名称至少2个字符' },
              { max: 128, message: '租户名称不能超过128个字符' },
            ]}
          >
            <Input
              placeholder="请输入租户名称"
              size="large"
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
                创建租户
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

export default TenantCreate;
