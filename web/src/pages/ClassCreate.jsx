import React, { useState } from 'react'
import { Card, Form, Input, Button, Space, Select, message } from 'antd'
import { LeftOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'
import { classService } from '../services/classService'

const { Option } = Select
const { TextArea } = Input

function ClassCreate() {
  const navigate = useNavigate()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  
  // 科目选项
  const subjects = [
    { value: 'chinese', label: '语文' },
    { value: 'math', label: '数学' },
    { value: 'english', label: '英语' },
    { value: 'physics', label: '物理' },
    { value: 'chemistry', label: '化学' },
    { value: 'biology', label: '生物' },
    { value: 'history', label: '历史' },
    { value: 'geography', label: '地理' },
    { value: 'politics', label: '政治' }
  ]

  // 处理表单提交
  const onFinish = async (values) => {
    setLoading(true)
    try {
      console.log('Form values:', values)
      
      // 调用API创建班级
      const response = await classService.createClass(values)
      
      if (response.code === 200) {
        message.success('班级创建成功')
        // 跳转到首页
        navigate('/')
      } else {
        throw new Error(response.message || '班级创建失败')
      }
    } catch (error) {
      console.error('Create class error:', error)
      message.error('班级创建失败，请稍后重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
          <h2 style={{ margin: 0 }}>添加班级</h2>
        </div>
      </div>

      <Card>
        <Form
          form={form}
          name="classCreate"
          onFinish={onFinish}
          layout="vertical"
          style={{ maxWidth: 800 }}
        >
          {/* 班级基本信息 */}
          <Form.Item
            name="name"
            label="班级名称"
            rules={[{ required: true, message: '请输入班级名称!' }, { min: 2, max: 20, message: '班级名称长度为2-20个字符' }]}
          >
            <Input placeholder="请输入班级名称，如：高一(1)班" />
          </Form.Item>

          <Form.Item
            name="description"
            label="班级描述"
            rules={[{ required: false, max: 200, message: '班级描述不能超过200个字符' }]}
          >
            <TextArea rows={3} placeholder="请输入班级描述（可选）" />
          </Form.Item>

          <Form.Item
            name="subjects"
            label="教授科目"
            rules={[{ required: true, message: '请选择教授科目!' }]}
          >
            <Select
              mode="multiple"
              placeholder="请选择教授科目"
              style={{ width: '100%' }}
            >
              {subjects.map(subject => (
                <Option key={subject.value} value={subject.value}>
                  {subject.label}
                </Option>
              ))}
            </Select>
          </Form.Item>

          {/* 提交按钮 */}
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={loading} size="large">
                创建班级
              </Button>
              <Button onClick={() => navigate('/')} size="large">
              取消
            </Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

export default ClassCreate