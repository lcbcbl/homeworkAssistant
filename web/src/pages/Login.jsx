import React from 'react'
import { Card, Button, Form, Input, message, Typography } from 'antd'
import { UserOutlined, LockOutlined, LoginOutlined } from '@ant-design/icons'
import { useNavigate, useLocation } from 'react-router-dom'
import { authService } from '../services/authService'

const { Title, Text } = Typography

function Login() {
  const navigate = useNavigate()
  const location = useLocation()
  const [loading, setLoading] = React.useState(false)
  
  // 获取登录前的位置，用于登录后跳转
  const from = location.state?.from?.pathname || '/'

  const onFinish = async (values) => {
    setLoading(true)
    try {
      const response = await authService.login(values.username, values.password)
      if (response.code === 200) {
        message.success('登录成功')
        navigate(from, { replace: true })
      } else {
        message.error(response.message || '登录失败')
      }
    } catch (error) {
      console.error('Login error:', error)
      message.error('登录失败，请检查网络连接或用户名密码')
    } finally {
      setLoading(false)
    }
  }

  const onFinishFailed = (errorInfo) => {
    console.log('Failed:', errorInfo)
    message.error('表单验证失败，请检查输入')
  }

  return (
    <div style={{
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      minHeight: '100vh',
      background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
      padding: '20px'
    }}>
      <Card
        style={{
          width: 420,
          borderRadius: '16px',
          boxShadow: '0 8px 32px rgba(0, 0, 0, 0.1)',
          border: 'none',
          overflow: 'hidden'
        }}
        bodyStyle={{
          padding: '32px',
          backgroundColor: '#ffffff'
        }}
      >
        <div style={{
          textAlign: 'center',
          marginBottom: '32px'
        }}>
          <div style={{
            width: 80,
            height: 80,
            backgroundColor: '#667eea',
            borderRadius: '50%',
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center',
            margin: '0 auto 16px',
            boxShadow: '0 4px 16px rgba(102, 126, 234, 0.3)'
          }}>
            <LoginOutlined style={{ fontSize: '40px', color: '#ffffff' }} />
          </div>
          <Title level={2} style={{
            margin: 0,
            color: '#1f2937',
            fontWeight: '600'
          }}>
            作业批改系统
          </Title>
          <Text style={{
            color: '#6b7280',
            fontSize: '14px'
          }}>
            登录您的账号，开始高效批改作业
          </Text>
        </div>

        <Form
          name="login"
          initialValues={{ remember: true }}
          onFinish={onFinish}
          onFinishFailed={onFinishFailed}
          autoComplete="off"
          layout="vertical"
        >
          <Form.Item
            label="用户名"
            name="username"
            rules={[
              { required: true, message: '请输入用户名!' },
              { min: 3, max: 20, message: '用户名长度为3-20个字符' }
            ]}
            labelCol={{ span: 24 }}
            wrapperCol={{ span: 24 }}
          >
            <Input
              prefix={<UserOutlined style={{ color: '#9ca3af' }} />}
              placeholder="请输入用户名"
              size="large"
              style={{
                borderRadius: '8px',
                height: '48px',
                borderColor: '#e5e7eb',
                fontSize: '16px'
              }}
            />
          </Form.Item>

          <Form.Item
            label="密码"
            name="password"
            rules={[
              { required: true, message: '请输入密码!' },
              { min: 6, message: '密码长度至少为6个字符' }
            ]}
            labelCol={{ span: 24 }}
            wrapperCol={{ span: 24 }}
          >
            <Input.Password
              prefix={<LockOutlined style={{ color: '#9ca3af' }} />}
              placeholder="请输入密码"
              size="large"
              style={{
                borderRadius: '8px',
                height: '48px',
                borderColor: '#e5e7eb',
                fontSize: '16px'
              }}
              visibilityToggle
            />
          </Form.Item>

          <Form.Item wrapperCol={{ span: 24 }}>
            <Button
              type="primary"
              htmlType="submit"
              block
              loading={loading}
              size="large"
              icon={<LoginOutlined />}
              style={{
                borderRadius: '8px',
                height: '48px',
                fontSize: '16px',
                fontWeight: '600',
                backgroundColor: '#667eea',
                borderColor: '#667eea',
                boxShadow: '0 4px 12px rgba(102, 126, 234, 0.3)',
                '&:hover': {
                  backgroundColor: '#5a67d8',
                  borderColor: '#5a67d8'
                }
              }}
            >
              登录
            </Button>
          </Form.Item>
        </Form>

        <div style={{
          textAlign: 'center',
          marginTop: '24px',
          paddingTop: '24px',
          borderTop: '1px solid #e5e7eb'
        }}>
          <Text style={{
            color: '#6b7280',
            fontSize: '14px'
          }}>
            © 2024 作业批改系统 | 高效、便捷的作业管理解决方案
          </Text>
        </div>
      </Card>
    </div>
  )
}

export default Login