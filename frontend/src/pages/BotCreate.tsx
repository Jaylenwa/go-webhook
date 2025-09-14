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
  Row,
  Col,
} from 'antd';
import { SaveOutlined, ArrowLeftOutlined } from '@ant-design/icons';
import { botService, tenantService, groupService } from '../services';
import { CreateBotRequest, Tenant, Group } from '../types';

const { Title } = Typography;
const { Option } = Select;
const { TextArea } = Input;

const BotCreate: React.FC = () => {
  const navigate = useNavigate();
  const [form] = Form.useForm();
  const [loading, setLoading] = React.useState(false);
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [groups, setGroups] = useState<Group[]>([]);
  const [selectedTenant, setSelectedTenant] = useState<number>();

  useEffect(() => {
    fetchTenants();
  }, []);

  useEffect(() => {
    if (selectedTenant) {
      fetchGroups(selectedTenant);
    }
  }, [selectedTenant]);

  const fetchTenants = async () => {
    try {
      const response = await tenantService.getTenants(1, 1000);
      setTenants(response.data);
    } catch (error) {
      message.error('获取租户列表失败');
    }
  };

  const fetchGroups = async (tenantId: number) => {
    try {
      const response = await groupService.getGroups(tenantId, 1, 1000);
      setGroups(response.data);
    } catch (error) {
      message.error('获取群组列表失败');
    }
  };

  const onFinish = async (values: CreateBotRequest) => {
    try {
      setLoading(true);
      await botService.createBot(values);
      message.success('机器人创建成功！');
      navigate('/bots');
    } catch (error) {
      message.error('机器人创建失败，请重试');
    } finally {
      setLoading(false);
    }
  };

  const handleCancel = () => {
    navigate('/bots');
  };

  const handleTenantChange = (tenantId: number) => {
    setSelectedTenant(tenantId);
    form.setFieldsValue({ group_id: undefined });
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
        <Title level={2} style={{ margin: 0 }}>创建机器人</Title>
      </Space>

      <Card style={{ maxWidth: 800 }}>
        <Form
          form={form}
          layout="vertical"
          onFinish={onFinish}
          initialValues={{
            permissions: {
              send_message: true,
              read_message: true,
            },
          }}
        >
          <Row gutter={16}>
            <Col span={12}>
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
                  onChange={handleTenantChange}
                >
                  {tenants.map(tenant => (
                    <Option key={tenant.id} value={tenant.id}>
                      {tenant.name}
                    </Option>
                  ))}
                </Select>
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="group_id"
                label="所属群组"
                rules={[
                  { required: true, message: '请选择所属群组' },
                ]}
              >
                <Select
                  placeholder="请先选择租户"
                  size="large"
                  disabled={!selectedTenant}
                >
                  {groups.map(group => (
                    <Option key={group.id} value={group.id}>
                      {group.name}
                    </Option>
                  ))}
                </Select>
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="name"
                label="机器人名称"
                rules={[
                  { required: true, message: '请输入机器人名称' },
                  { min: 2, message: '机器人名称至少2个字符' },
                  { max: 128, message: '机器人名称不能超过128个字符' },
                ]}
              >
                <Input
                  placeholder="请输入机器人名称"
                  size="large"
                />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="description"
                label="机器人描述"
                rules={[
                  { max: 500, message: '机器人描述不能超过500个字符' },
                ]}
              >
                <Input
                  placeholder="请输入机器人描述（可选）"
                  size="large"
                />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item label="权限设置">
            <Row gutter={16}>
              <Col span={8}>
                <Form.Item
                  name={['permissions', 'send_message']}
                  valuePropName="checked"
                  noStyle
                >
                  <Switch
                    checkedChildren="允许发送消息"
                    unCheckedChildren="禁止发送消息"
                  />
                </Form.Item>
              </Col>
              <Col span={8}>
                <Form.Item
                  name={['permissions', 'read_message']}
                  valuePropName="checked"
                  noStyle
                >
                  <Switch
                    checkedChildren="允许读取消息"
                    unCheckedChildren="禁止读取消息"
                  />
                </Form.Item>
              </Col>
              <Col span={8}>
                <Form.Item
                  name={['permissions', 'admin']}
                  valuePropName="checked"
                  noStyle
                >
                  <Switch
                    checkedChildren="管理员权限"
                    unCheckedChildren="普通权限"
                  />
                </Form.Item>
              </Col>
            </Row>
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
                创建机器人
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

export default BotCreate;
