import React, { useState, useEffect } from 'react'
import { Card, Form, Input, Button, Select, Space, message, DatePicker } from 'antd'
import { LeftOutlined } from '@ant-design/icons'
import { useNavigate, useLocation } from 'react-router-dom'
import { classService } from '../services/classService'
import { assignmentService } from '../services/assignmentService'

const { TextArea } = Input
const { Option } = Select

function AssignmentCreate() {
  const navigate = useNavigate()
  const location = useLocation()
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)
  const [classes, setClasses] = useState([])
  
  // 从URL获取classId参数
  const classId = new URLSearchParams(location.search).get('classId')

  // 获取班级列表
  useEffect(() => {
    const fetchClasses = async () => {
      try {
        const response = await classService.getClassList()
        if (response.code === 200) {
          setClasses(response.data)
          
          // 如果URL中有classId，自动选择该班级
          if (classId) {
            form.setFieldsValue({ classId })
          }
        } else {
          throw new Error(response.message || '获取班级列表失败')
        }
      } catch (error) {
        console.error('Failed to fetch classes:', error)
        message.error('获取班级列表失败')
      }
    }
    
    fetchClasses()
  }, [classId, form])

  // 处理表单提交
  const onFinish = async (values) => {
    setLoading(true)
    try {
      // 调用创建作业API
      const assignmentData = { ...values };
      
      // 转换full_score为数字类型
      if (assignmentData.full_score) {
        assignmentData.full_score = parseFloat(assignmentData.full_score);
      }
      
      if (values.due_date) {
        assignmentData.due_date = values.due_date.format('YYYY-MM-DD HH:mm:ss');
      }
      const response = await assignmentService.createAssignment(assignmentData)
      
      if (response.code === 200) {
        message.success('作业创建成功')
        
        // 跳转到首页
        navigate('/')
      } else {
        throw new Error(response.message || '作业创建失败')
      }
    } catch (error) {
      console.error('Failed to create assignment:', error)
      message.error('作业创建失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
          <h2 style={{ margin: 0 }}>创建新作业</h2>
        </div>
      </div>

      <Card>
        <Form
          form={form}
          name="assignmentCreate"
          onFinish={onFinish}
          layout="vertical"
          style={{ maxWidth: 800 }}
        >
          {/* 基本信息 */}
          <Form.Item
            name="title"
            label="作业标题"
            rules={[{ required: true, message: '请输入作业标题!' }, { min: 2, max: 100, message: '作业标题长度为2-100个字符' }]}
          >
            <Input placeholder="请输入作业标题" />
          </Form.Item>

          <Form.Item
            name="class_id"
            label="所属班级"
            rules={[{ required: true, message: '请选择所属班级!' }]}
          >
            <Select placeholder="请选择班级">
              {classes.map(cls => (
                <Option key={cls.id} value={cls.id}>{cls.name}</Option>
              ))}
            </Select>
          </Form.Item>

          <Form.Item
            name="description"
            label="作业描述"
            rules={[{ required: false, max: 500, message: '作业描述不能超过500个字符' }]}
          >
            <TextArea rows={4} placeholder="请输入作业描述（可选）" />
          </Form.Item>

          <Form.Item
            name="score_type"
            label="成绩类型"
            rules={[{ required: true, message: '请选择成绩类型!' }]}
          >
            <Select placeholder="请选择成绩类型">
              <Option value="percentage">百分制</Option>
              <Option value="grade">等级制</Option>
            </Select>
          </Form.Item>

          <Form.Item
            noStyle
            shouldUpdate={(prevValues, currentValues) => prevValues.score_type !== currentValues.score_type}
          >
            {({ getFieldValue }) => {
              const scoreType = getFieldValue('score_type');
              if (scoreType === 'percentage') {
                return (
                  <Form.Item
                    name="full_score"
                    label="满分"
                    rules={[
                      { required: true, message: '请输入满分!' },
                      { 
                        validator: (_, value) => {
                          const numValue = parseFloat(value);
                          if (isNaN(numValue) || numValue < 1 || numValue > 1000) {
                            return Promise.reject(new Error('满分必须在1-1000之间'));
                          }
                          return Promise.resolve();
                        }
                      }
                    ]}
                  >
                    <Input type="number" placeholder="请输入满分" style={{ width: 120 }} />
                  </Form.Item>
                );
              } else if (scoreType === 'grade') {
                return (
                  <Form.Item
                    name="grade_config"
                    label="等级配置"
                    rules={[{ required: true, message: '请输入等级配置!' }]}
                  >
                    <Input.TextArea 
                      rows={3} 
                      placeholder="请输入等级配置，用逗号分隔，如：A+,A,A-,B+,B 或 优+,优,良,中,及格,不及格"
                      tooltip="请按从高到低的顺序输入等级，用逗号分隔"
                    />
                  </Form.Item>
                );
              }
              return null;
            }}
          </Form.Item>

          <Form.Item
            name="due_date"
            label="截止日期"
            rules={[{ required: false, message: '请选择截止日期!' }]}
          >
            <DatePicker showTime placeholder="选择截止日期（可选）" style={{ width: '100%' }} />
          </Form.Item>

          {/* 提交按钮 */}
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={loading} size="large">
                创建作业
              </Button>
              <Button onClick={() => navigate(-1)} size="large">
                取消
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Card>
    </div>
  )
}

export default AssignmentCreate