import React, { useState, useEffect } from 'react'
import { Card, Tabs, Table, Button, Space, Statistic, Row, Col, Tag, Descriptions, message, Modal, Input, Form, Select } from 'antd'
import { useParams, Link, useNavigate } from 'react-router-dom'
import { EditOutlined, DeleteOutlined, FileTextOutlined, EyeOutlined, LeftOutlined, PlusOutlined } from '@ant-design/icons'
import { classService } from '../services/classService'
import { assignmentService } from '../services/assignmentService'
import { studentService } from '../services/studentService'

const { TabPane } = Tabs

// 作业列表列配置
const assignmentColumns = [
  {
    title: '作业标题',
    dataIndex: 'title',
    key: 'title',
  },
  {
    title: '作业类型',
    dataIndex: 'type',
    key: 'type',
    render: (type) => (
      <Tag color={type === 'homework' ? 'blue' : 'orange'}>
        {type === 'homework' ? '作业' : '考试'}
      </Tag>
    ),
  },
  {
    title: '截止日期',
    dataIndex: 'dueDate',
    key: 'dueDate',
  },
  {
    title: '批改进度',
    key: 'progress',
    render: (_, record) => {
      // 避免除以0导致NaN
      const totalCount = record.totalCount || 0
      const gradingCount = record.gradingCount || 0
      const progress = totalCount > 0 ? Math.round((gradingCount / totalCount) * 100) : 0
      return (
        <div>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
            <span>{progress}%</span>
            <span>{gradingCount}/{totalCount}</span>
          </div>
          <div style={{ width: '100%', height: 8, background: '#f0f2f5', borderRadius: 4 }}>
            <div 
              style={{ 
                width: `${progress}%`, 
                height: '100%', 
                background: '#1E88E5', 
                borderRadius: 4,
                transition: 'width 0.3s ease'
              }} 
            />
          </div>
        </div>
      )
    },
  },
  {
    title: '状态',
    dataIndex: 'status',
    key: 'status',
    render: (status) => {
      let statusText = '草稿'
      let statusColor = 'default'
      if (status === 'published' || status === 'grading') {
        statusText = '批改中'
        statusColor = 'blue'
      } else if (status === 'completed') {
        statusText = '已完成'
        statusColor = 'green'
      }
      return (
        <Tag color={statusColor}>
          {statusText}
        </Tag>
      )
    },
  },
  {
    title: '操作',
    key: 'action',
    render: (_, record) => (
      <Space size="middle">
        <Button type="link" size="small" icon={<EyeOutlined />}>
          查看详情
        </Button>
        <Button type="primary" size="small" icon={<FileTextOutlined />}>
          <Link to={`/assignments/${record.id}/grading`}>批改作业</Link>
        </Button>
      </Space>
    ),
  },
]

function ClassDetail() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [classDetail, setClassDetail] = useState(null)
  const [students, setStudents] = useState([])
  const [assignments, setAssignments] = useState([])
  const [loading, setLoading] = useState(true)
  
  // 学生录入模态框状态
  const [isModalVisible, setIsModalVisible] = useState(false)
  const [form] = Form.useForm()
  const [mode, setMode] = useState('single') // 'single' 或 'batch'
  
  // 编辑班级信息模态框状态
  const [isEditModalVisible, setIsEditModalVisible] = useState(false)
  const [editForm] = Form.useForm()
  const [editMode, setEditMode] = useState('name') // 'name' 或 'description'
  
  // 批量录入的学生列表
  const [batchStudents, setBatchStudents] = useState([])
  
  // 学生列表列配置
  const studentColumns = [
    {
      title: '学号',
      dataIndex: 'studentId',
      key: 'studentId',
    },
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '性别',
      dataIndex: 'gender',
      key: 'gender',
      render: (gender) => (
        <Tag color={gender === 'male' ? 'blue' : 'pink'}>
          {gender === 'male' ? '男' : '女'}
        </Tag>
      ),
    },
    {
      title: '家长联系方式',
      dataIndex: 'parentContact',
      key: 'parentContact',
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space size="middle">
          <Button type="link" size="small" icon={<EyeOutlined />}>
            查看详情
          </Button>
          <Button type="link" size="small" icon={<EditOutlined />}>
            编辑
          </Button>
          <Button type="link" size="small" danger icon={<DeleteOutlined />} onClick={() => handleDeleteStudent(record.id)}>
            删除
          </Button>
        </Space>
      ),
    },
  ]
  
  // 显示学生录入模态框
  const showModal = (selectedMode = 'single') => {
    setMode(selectedMode)
    setIsModalVisible(true)
    form.resetFields()
    setBatchStudents([])
  }
  
  // 隐藏学生录入模态框
  const handleCancel = () => {
    setIsModalVisible(false)
    form.resetFields()
    setBatchStudents([])
  }
  
  // 处理单个学生添加
  const handleSingleSubmit = async (values) => {
    try {
      const response = await studentService.addStudent({
        ...values,
        classId: id
      })
      if (response.code === 200) {
        message.success('学生添加成功')
        fetchStudents()
        handleCancel()
      } else {
        throw new Error(response.message || '添加学生失败')
      }
    } catch (error) {
      console.error('Failed to add student:', error)
      message.error('添加学生失败')
    }
  }
  
  // 处理批量学生录入
  const handleBatchSubmit = async () => {
    try {
      const response = await studentService.batchAddStudents({
        classId: id,
        students: batchStudents
      })
      if (response.code === 200) {
        message.success(`成功添加 ${response.data.count} 名学生`)
        fetchStudents()
        handleCancel()
      } else {
        throw new Error(response.message || '批量添加学生失败')
      }
    } catch (error) {
      console.error('Failed to batch add students:', error)
      message.error('批量添加学生失败')
    }
  }
  
  // 处理删除学生
  const handleDeleteStudent = async (studentId) => {
    try {
      const response = await studentService.deleteStudent(studentId)
      if (response.code === 200) {
        message.success('学生删除成功')
        fetchStudents()
      } else {
        throw new Error(response.message || '删除学生失败')
      }
    } catch (error) {
      console.error('Failed to delete student:', error)
      message.error('删除学生失败')
    }
  }

  // 处理批量录入文本变化
  const handleBatchTextChange = (e) => {
    const text = e.target.value
    // 按中文逗号、英文逗号或回车分割，去除空项
    const names = text.split(/[,，\n]/).map(name => name.trim()).filter(name => name)
    // 转换为学生对象数组
    const students = names.map(name => ({
      name,
      studentId: '', // 学号可以后续编辑
      gender: 'male', // 默认性别
      parentContact: '', // 默认联系方式为空
      status: 'active' // 默认状态活跃
    }))
    setBatchStudents(students)
  }
  
  // 处理编辑按钮点击事件
  const handleEditClick = (mode) => {
    setEditMode(mode)
    setIsEditModalVisible(true)
    // 初始化表单数据
    editForm.setFieldsValue({
      [mode]: classDetail[mode]
    })
  }
  
  // 处理编辑提交
  const handleEditSubmit = async (values) => {
    try {
      const response = await classService.updateClass(id, values)
      if (response.code === 200) {
        message.success('班级信息更新成功')
        // 更新班级详情状态
        setClassDetail(prev => ({
          ...prev,
          ...values
        }))
        setIsEditModalVisible(false)
      } else {
        throw new Error(response.message || '更新班级信息失败')
      }
    } catch (error) {
      console.error('Failed to update class:', error)
      message.error('更新班级信息失败')
    }
  }
  
  // 获取班级学生列表
  const fetchStudents = async () => {
    try {
      const response = await studentService.getClassStudents(id)
      if (response.code === 200) {
        setStudents(response.data)
      } else {
        throw new Error(response.message || '获取学生列表失败')
      }
    } catch (error) {
      console.error('Failed to fetch students:', error)
      message.error('获取学生列表失败')
    }
  }
  
  // 获取班级详情
  useEffect(() => {
    const fetchClassDetail = async () => {
      try {
        const response = await classService.getClassDetail(id)
        if (response.code === 200) {
          setClassDetail(response.data)
        } else {
          throw new Error(response.message || '获取班级详情失败')
        }
      } catch (error) {
        console.error('Failed to fetch class detail:', error)
        message.error('获取班级详情失败')
      }
    }
    
    // 获取班级作业列表
    const fetchAssignments = async () => {
      try {
        const response = await assignmentService.getClassAssignments(id)
        if (response.code === 200) {
          setAssignments(response.data)
        } else {
          throw new Error(response.message || '获取作业列表失败')
        }
      } catch (error) {
        console.error('Failed to fetch assignments:', error)
        message.error('获取作业列表失败')
      } finally {
        setLoading(false)
      }
    }
    
    fetchClassDetail()
    fetchStudents()
    fetchAssignments()
  }, [id])
  
  // 如果数据未加载完成，显示加载状态
  if (!classDetail || loading) {
    return <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '400px' }}>加载中...</div>
  }

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: 24 }}>
        <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
        <h2 style={{ margin: 0 }}>班级详情</h2>
      </div>
      
      {/* 班级基本信息 */}
      <Card style={{ marginBottom: 24 }}>
        <Descriptions title={classDetail.name} bordered>
          <Descriptions.Item label="班级描述">{classDetail.description || '-'}</Descriptions.Item>
          <Descriptions.Item label="学生人数">{classDetail.studentCount || 0}人</Descriptions.Item>
          <Descriptions.Item label="作业数量">{classDetail.assignmentCount || 0}份</Descriptions.Item>
          <Descriptions.Item label="创建时间">{classDetail.created_at || '-'}</Descriptions.Item>
          <Descriptions.Item label="状态">
            <Tag color={(classDetail.is_active || true) === true ? 'green' : 'red'}>
              {(classDetail.is_active || true) === true ? '活跃' : '禁用'}
            </Tag>
          </Descriptions.Item>
        </Descriptions>
      </Card>

      {/* 标签页导航 */}
      <Tabs defaultActiveKey="assignments">
        {/* 作业标签页 */}
        <TabPane tab="作业" key="assignments">
          <Card>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
              <h3 style={{ margin: 0 }}>班级作业</h3>
              <Button type="primary" icon={<FileTextOutlined />}>
                <Link to={`/assignments/create?classId=${id}`}>布置作业</Link>
              </Button>
            </div>
            <Table 
              columns={assignmentColumns} 
              dataSource={assignments} 
              rowKey="id" 
              pagination={{ pageSize: 10 }}
            />
          </Card>
        </TabPane>

        {/* 学生标签页 */}
        <TabPane tab="学生" key="students">
          <Card>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
              <h3 style={{ margin: 0 }}>班级学生</h3>
              <Space>
                <Button type="primary" icon={<PlusOutlined />} onClick={() => showModal('single')}>
                  添加学生
                </Button>
                <Button type="primary" icon={<EditOutlined />} onClick={() => showModal('batch')}>
                  批量录入
                </Button>
              </Space>
            </div>
            <Table 
              columns={studentColumns} 
              dataSource={students} 
              rowKey="id" 
              pagination={{ pageSize: 10 }}
            />
          </Card>
        </TabPane>

        {/* 统计标签页 */}
        <TabPane tab="统计" key="statistics">
          <div>
            {/* 统计卡片 */}
            <Row gutter={[16, 16]} style={{ marginBottom: 24 }}>
              <Col xs={24} sm={12} md={6}>
                <Card>
                  <Statistic
                    title="班级平均分"
                    value={85.5}
                    precision={1}
                    suffix="分"
                    valueStyle={{ color: '#3f8600' }}
                  />
                </Card>
              </Col>
              <Col xs={24} sm={12} md={6}>
                <Card>
                  <Statistic
                    title="作业完成率"
                    value={92}
                    suffix="%"
                    valueStyle={{ color: '#1E88E5' }}
                  />
                </Card>
              </Col>
              <Col xs={24} sm={12} md={6}>
                <Card>
                  <Statistic
                    title="最高分"
                    value={98}
                    suffix="分"
                    valueStyle={{ color: '#cf1322' }}
                  />
                </Card>
              </Col>
              <Col xs={24} sm={12} md={6}>
                <Card>
                  <Statistic
                    title="最低分"
                    value={60}
                    suffix="分"
                    valueStyle={{ color: '#fa8c16' }}
                  />
                </Card>
              </Col>
            </Row>

            {/* 图表区域 */}
            <Card title="成绩分布" style={{ marginBottom: 16 }}>
              <div style={{ height: 300, background: '#fafafa', display: 'flex', alignItems: 'center', justifyContent: 'center', borderRadius: 8 }}>
                <p style={{ color: '#999' }}>成绩分布图占位 - 可集成ECharts实现</p>
              </div>
            </Card>

            <Card title="作业完成趋势">
              <div style={{ height: 300, background: '#fafafa', display: 'flex', alignItems: 'center', justifyContent: 'center', borderRadius: 8 }}>
                <p style={{ color: '#999' }}>作业完成趋势图占位 - 可集成ECharts实现</p>
              </div>
            </Card>
          </div>
        </TabPane>

        {/* 设置标签页 */}
        <TabPane tab="设置" key="settings">
          <Card>
            <div style={{ maxWidth: 600 }}>
              <h3 style={{ marginBottom: 24 }}>班级设置</h3>
              <Descriptions bordered column={1}>
                <Descriptions.Item label="班级名称">
                  <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <span>{classDetail.name}</span>
                    <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEditClick('name')}>
                      编辑
                    </Button>
                  </div>
                </Descriptions.Item>
                <Descriptions.Item label="班级描述">
                  <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <span>{classDetail.description}</span>
                    <Button type="link" size="small" icon={<EditOutlined />} onClick={() => handleEditClick('description')}>
                      编辑
                    </Button>
                  </div>
                </Descriptions.Item>
                <Descriptions.Item label="班级状态">
                  <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <Tag color={classDetail.status === 'active' ? 'green' : 'red'}>
                      {classDetail.status === 'active' ? '活跃' : '禁用'}
                    </Tag>
                    <Button type="link" size="small" icon={<EditOutlined />}>
                      切换状态
                    </Button>
                  </div>
                </Descriptions.Item>
                <Descriptions.Item label="删除班级" span={3}>
                  <Button type="danger" size="large" icon={<DeleteOutlined />}>
                    删除班级
                  </Button>
                  <p style={{ color: '#999', fontSize: 12, marginTop: 8 }}>
                    注意：删除班级将同时删除班级内的所有学生和作业数据，此操作不可恢复
                  </p>
                </Descriptions.Item>
              </Descriptions>
            </div>
          </Card>
        </TabPane>
      </Tabs>
      
      {/* 学生录入模态框 */}
      <Modal
        title={mode === 'single' ? '添加学生' : '批量录入学生'}
        visible={isModalVisible}
        onCancel={handleCancel}
        footer={null}
        width={600}
      >
        {mode === 'single' ? (
          <Form
            form={form}
            layout="vertical"
            onFinish={handleSingleSubmit}
          >
            <Form.Item
              name="name"
              label="学生姓名"
              rules={[{ required: true, message: '请输入学生姓名' }]}
            >
              <Input placeholder="请输入学生姓名" />
            </Form.Item>
            <Form.Item
              name="studentId"
              label="学号"
            >
              <Input placeholder="请输入学号（可选）" />
            </Form.Item>
            <Form.Item
              name="gender"
              label="性别"
            >
              <Select placeholder="请选择性别（可选）">
                <Select.Option value="male">男</Select.Option>
                <Select.Option value="female">女</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item
              name="parentContact"
              label="家长联系方式"
            >
              <Input placeholder="请输入家长联系方式" />
            </Form.Item>
            <Form.Item
              name="status"
              label="状态"
              initialValue="active"
            >
              <Select>
                <Select.Option value="active">活跃</Select.Option>
                <Select.Option value="inactive">禁用</Select.Option>
              </Select>
            </Form.Item>
            <Form.Item style={{ textAlign: 'right' }}>
              <Space>
                <Button onClick={handleCancel}>取消</Button>
                <Button type="primary" htmlType="submit">
                  确认添加
                </Button>
              </Space>
            </Form.Item>
          </Form>
        ) : (
          <div>
            <div style={{ marginBottom: 16 }}>
              <h4>录入格式说明：</h4>
              <p style={{ color: '#666', fontSize: 12 }}>请输入学生姓名，用逗号或回车键分隔</p>
              <p style={{ color: '#666', fontSize: 12 }}>例如：张三,李四,王五</p>
            </div>
            <Form.Item>
              <Input.TextArea
                rows={6}
                placeholder="请输入学生姓名列表，用逗号或回车键分隔"
                onChange={handleBatchTextChange}
              />
            </Form.Item>
            {batchStudents.length > 0 && (
              <div style={{ marginBottom: 16 }}>
                <h4>预览 ({batchStudents.length} 名学生)：</h4>
                <div style={{ maxHeight: 200, overflowY: 'auto', border: '1px solid #f0f0f0', borderRadius: 4, padding: 12 }}>
                  {batchStudents.map((student, index) => (
                    <div key={index} style={{ marginBottom: 8 }}>
                      {index + 1}. {student.name}
                    </div>
                  ))}
                </div>
              </div>
            )}
            <div style={{ textAlign: 'right' }}>
              <Space>
                <Button onClick={handleCancel}>取消</Button>
                <Button 
                  type="primary" 
                  onClick={handleBatchSubmit}
                  disabled={batchStudents.length === 0}
                >
                  确认录入
                </Button>
              </Space>
            </div>
          </div>
        )}
      </Modal>
      
      {/* 编辑班级信息模态框 */}
      <Modal
        title={editMode === 'name' ? '编辑班级名称' : '编辑班级描述'}
        visible={isEditModalVisible}
        onCancel={() => setIsEditModalVisible(false)}
        footer={null}
        width={600}
      >
        <Form
          form={editForm}
          layout="vertical"
          onFinish={handleEditSubmit}
        >
          {editMode === 'name' ? (
            <Form.Item
              name="name"
              label="班级名称"
              rules={[{ required: true, message: '请输入班级名称' }]}
            >
              <Input placeholder="请输入班级名称" />
            </Form.Item>
          ) : (
            <Form.Item
              name="description"
              label="班级描述"
            >
              <Input.TextArea
                placeholder="请输入班级描述"
                rows={4}
              />
            </Form.Item>
          )}
          <Form.Item style={{ textAlign: 'right' }}>
            <Space>
              <Button onClick={() => setIsEditModalVisible(false)}>取消</Button>
              <Button type="primary" htmlType="submit">
                保存修改
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}

export default ClassDetail