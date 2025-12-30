import React, { useState, useEffect } from 'react'
import { Button, Card, Form, Input, Table, Tag, Layout, Space, message, Spin, Modal, Radio } from 'antd'
import { CheckOutlined, EditOutlined, SaveOutlined, LeftOutlined } from '@ant-design/icons'
import { useNavigate, useParams } from 'react-router-dom'
import { get, post, put } from '../services/api'

const { Content, Sider } = Layout
const { TextArea } = Input

// 待批改学生列表列配置
const pendingColumns = [
  {
    title: '姓名',
    dataIndex: 'name',
    key: 'name',
    sorter: (a, b) => a.name.localeCompare(b.name),
  },
]

function AssignmentGrading() {
  const navigate = useNavigate()
  const { id } = useParams()
  const [selectedStudent, setSelectedStudent] = useState(null)
  const [form] = Form.useForm()
  
  // 状态管理
  const [assignment, setAssignment] = useState(null)
  const [students, setStudents] = useState([])
  const [gradedStudents, setGradedStudents] = useState([])
  const [loading, setLoading] = useState(true)
  
  // 定义等级选项
  const gradeOptions = ['A', 'B', 'C', 'D', 'E']
  
  // 获取作业详情和成绩数据
  useEffect(() => {
    const fetchData = async () => {
      try {
        setLoading(true)
        console.log('开始获取数据，作业ID:', id)
        
        // 获取作业详情
        const assignmentResponse = await get(`/assignments/${id}`)
        console.log('作业详情响应:', assignmentResponse)
        setAssignment(assignmentResponse.data)
        
        // 获取作业批改信息（包含待批改和已批改学生）
        const gradingInfoResponse = await get(`/assignments/${id}/grading-info`)
        console.log('批改信息响应:', gradingInfoResponse)
        // 确保学生列表始终是数组
        setStudents(gradingInfoResponse.data.pendingStudents || [])
        setGradedStudents(gradingInfoResponse.data.gradedStudents || [])
      } catch (error) {
        console.error('获取数据失败:', error)
        message.error('获取数据失败，请重试')
        // 出错时重置为默认值
        setStudents([])
        setGradedStudents([])
      } finally {
        setLoading(false)
        console.log('数据加载完成')
      }
    }
    
    fetchData()
  }, [id])
  
  // 已批改学生列表列配置（根据scoreType动态生成）
  const getGradedColumns = () => {
    const baseColumns = [
      {
        title: '学号',
        dataIndex: 'student_id_number',
        key: 'student_id_number',
      },
      {
        title: '姓名',
        dataIndex: 'name',
        key: 'name',
      },
    ]
    
    // 根据scoreType添加成绩列
    if (assignment && assignment.score_type === 'percentage') {
      baseColumns.push({
        title: '成绩',
        dataIndex: 'score',
        key: 'score',
        render: (score) => (
          <span style={{ fontWeight: 'bold' }}>{score}</span>
        ),
      })
    } else {
      baseColumns.push({
        title: '等级',
        dataIndex: 'grade',
        key: 'grade',
        render: (grade) => (
          <span style={{ fontWeight: 'bold' }}>{grade}</span>
        ),
      })
    }
    
    baseColumns.push(
      {
        title: '评语',
        dataIndex: 'comments',
        key: 'comments',
        render: (comments) => comments || '-',
      },
      {
        title: '批改时间',
        dataIndex: 'graded_at',
        key: 'graded_at',
      }
    )
    
    return baseColumns
  }

  // 处理学生选择
  const handleStudentSelect = (record) => {
    // 检查记录是否来自已批改列表（是否包含score或grade）
    const isGraded = !!(record.score !== undefined || record.grade !== undefined || record.graded)
    
    // 保存原始记录，确保不会丢失任何信息
    setSelectedStudent({
      ...record,
      graded: isGraded
    })
    
    form.setFieldsValue({
      score: record.score || '',
      grade: record.grade || '',
      comments: record.comments || ''
    })
  }

  // 处理表单提交
  const onFinish = async (values) => {
    console.log('Success:', values)
    
    if (!selectedStudent || !assignment) return
    
    try {
      // 确定正确的学生ID：对于已批改学生，使用student_id字段；对于待批改学生，使用id字段
      const actualStudentId = selectedStudent.graded ? selectedStudent.student_id : selectedStudent.id
      
      // 准备成绩数据
      const scoreData = {
        assignment_id: assignment.id,
        student_id: actualStudentId,
        comments: values.comments,
        graded_at: new Date().toISOString()
      }
      
      // 根据成绩类型处理成绩数据
      if (assignment.score_type === 'percentage') {
        scoreData.score = parseFloat(values.score)
      } else {
        scoreData.grade = values.grade
      }
      
      // 调用API提交成绩
      const response = await post(`/scores`, scoreData)
      
      // 检查响应是否成功
      if (response.code === 200) {
        // 更新本地状态
        if (selectedStudent.graded) {
          // 如果是已批改学生，更新已批改列表
          setGradedStudents(prevGraded => {
            // 创建新的学生对象，包含原始记录的所有信息和更新后的成绩
            const updatedStudent = {
              ...selectedStudent,
              score: scoreData.score,
              grade: scoreData.grade,
              comments: scoreData.comments,
              graded_at: new Date().toLocaleString()
              // 保留原始记录的所有字段，包括正确的student_id_number
            }
            
            // 过滤掉当前学生的成绩记录
            const filteredStudents = prevGraded.filter(student => student.id !== selectedStudent.id)
            
            // 将更新后的学生添加到列表开头
            return [updatedStudent, ...filteredStudents]
          })
        } else {
          // 如果是待批改学生，从待批改列表中移除，并添加到已批改列表
          setStudents(prevStudents => prevStudents.filter(student => student.id !== selectedStudent.id))
          
          // 创建新的已批改学生对象，包含学生的所有信息和成绩
          const newGradedStudent = {
            ...selectedStudent,
            ...scoreData,
            // 保存原始学生的id作为student_id
            student_id: selectedStudent.id,
            // 使用学生的student_id作为学号
            student_id_number: selectedStudent.student_id,
            graded: true,
            graded_at: new Date().toLocaleString()
          }
          
          // 添加到已批改列表开头
          setGradedStudents(prevGraded => [newGradedStudent, ...prevGraded])
        }
        
        message.success('成绩提交成功')
        
        // 清空表单和选中状态
        form.resetFields()
        setSelectedStudent(null)
      } else {
        throw new Error(response.message || '提交成绩失败')
      }
    } catch (error) {
      console.error('提交成绩失败:', error)
      message.error('提交成绩失败，请重试')
    }
  }
  
  // 处理完成批改
  const handleCompleteGrading = async () => {
    if (!assignment) return
    
    // 显示二次确认弹窗
    Modal.confirm({
      title: '确认完成批改',
      content: (
        <div>
          <p>确定要完成该作业的批改吗？</p>
          {students.length > 0 && (
            <div style={{ marginTop: 16 }}>
              <p style={{ fontWeight: 'bold', marginBottom: 8 }}>以下学生尚未提交作业：</p>
              <ul>
                {students.map(student => (
                  <li key={student.id}>{student.name}</li>
                ))}
              </ul>
            </div>
          )}
        </div>
      ),
      onOk: async () => {
        try {
          // 调用API更新作业状态为已完成
          const response = await put(`/assignments/${assignment.id}/status`, {
            status: 'completed'
          })
          
          // 检查响应是否成功
          if (response.code === 200) {
            message.success('作业批改已完成')
            // 跳转到作业详情页面或返回上一页
            navigate(-1)
          } else {
            throw new Error(response.message || '完成批改失败')
          }
        } catch (error) {
          console.error('完成批改失败:', error)
          message.error('完成批改失败，请重试')
        }
      },
      onCancel: () => {
        console.log('取消完成批改')
      }
    })
  }

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: 24 }}>
        <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
        <h2 style={{ margin: 0 }}>作业批改</h2>
      </div>
      
      {loading ? (
        <div style={{ textAlign: 'center', padding: '48px 0' }}>
          <Spin size="large" />
        </div>
      ) : assignment ? (
        <>          
          {/* 作业基本信息 */}
          <Card style={{ marginBottom: 24 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <div>
                <h3 style={{ margin: 0 }}>{assignment?.title || '加载中...'}</h3>
                <p style={{ margin: '4px 0 16px' }}>{assignment?.description || ''}</p>
                <Space>
                  <Tag color="blue">满分: {assignment?.full_score || 0}</Tag>
                  <Tag color="orange">截止日期: {assignment?.due_date ? new Date(assignment.due_date).toLocaleDateString() : '-'}</Tag>
                  <Tag color="cyan">已批改: {gradedStudents.length}</Tag>
                  <Tag color="magenta">待批改: {students.length}</Tag>
                </Space>
              </div>
              <div>
                <Button 
                  type="primary" 
                  icon={<CheckOutlined />}
                  onClick={handleCompleteGrading}
                >
                  完成批改
                </Button>
              </div>
            </div>
          </Card>

          {/* 左右分栏布局 */}
          <Layout style={{ minHeight: 600 }}>
            {/* 左侧：待批改学生列表 */}
            <Sider width={400} style={{ background: '#fff', borderRight: '1px solid #f0f0f0' }}>
              <Card title="待批改学生" bordered={false}>
                <div style={{ marginBottom: 16 }}>
                  <Button type="dashed" block icon={<EditOutlined />}>
                    批量导入成绩
                  </Button>
                </div>
                <Table
                  columns={pendingColumns}
                  dataSource={students}
                  rowKey="id"
                  pagination={{ pageSize: 10 }}
                  onRow={(record) => ({
                    onClick: () => handleStudentSelect(record),
                    className: selectedStudent?.id === record.id ? 'ant-table-row-selected' : '',
                  })}
                  rowClassName={(record) => 
                    selectedStudent?.id === record.id ? 'ant-table-row-selected' : ''
                  }
                />
              </Card>
            </Sider>

            {/* 右侧：成绩录入和已批改学生列表 */}
            <Content style={{ padding: '0 24px', background: '#fff' }}>
              <Card title="成绩录入" style={{ marginBottom: 24 }}>
                {selectedStudent ? (
                  <Form
                    form={form}
                    name="grading"
                    onFinish={onFinish}
                    autoComplete="off"
                    layout="vertical"
                  >
                    <div style={{ marginBottom: 16 }}>
                      <h4 style={{ margin: 0 }}>
                        正在批改: <strong>{selectedStudent.name}</strong> (学号: {selectedStudent.student_id_number || selectedStudent.student_id || selectedStudent.id})
                      </h4>
                    </div>

                    {/* 根据作业的score_type动态显示成绩录入方式 */}
                    {assignment && assignment.score_type === 'percentage' ? (
                      <Form.Item
                        label="成绩"
                        name="score"
                        rules={[
                          { required: true, message: '请输入成绩!' },
                          { pattern: /^\d+(\.\d+)?$/, message: '成绩必须是数字!' },
                          { transform: (value) => parseFloat(value), min: 0, max: assignment.full_score, message: `成绩必须在0-${assignment.full_score}之间!` }
                        ]}
                      >
                        <Input 
                          type="number" 
                          placeholder={`请输入成绩 (0-${assignment.full_score})`}
                          style={{ maxWidth: 200 }}
                        />
                      </Form.Item>
                    ) : assignment ? (
                      <Form.Item
                        label="等级"
                        name="grade"
                        rules={[{ required: true, message: '请选择等级!' }]}
                      >
                        <Radio.Group style={{ display: 'flex', gap: '12px', flexWrap: 'wrap' }}>
                          {gradeOptions.map(grade => (
                            <Radio.Button
                              key={grade}
                              value={grade}
                              style={{
                                width: '40px',
                                height: '40px',
                                border: '2px solid #d9d9d9',
                                borderRadius: '4px',
                                display: 'flex',
                                justifyContent: 'center',
                                alignItems: 'center',
                                fontSize: '16px',
                                fontWeight: 'bold',
                                padding: 0,
                                margin: 0
                              }}
                            >
                              {grade}
                            </Radio.Button>
                          ))}
                        </Radio.Group>
                      </Form.Item>
                    ) : null}

                    <Form.Item
                      label="评语"
                      name="comments"
                    >
                      <TextArea 
                        rows={4} 
                        placeholder="请输入评语"
                      />
                    </Form.Item>

                    <Form.Item>
                      <Space>
                        <Button type="primary" htmlType="submit" icon={<SaveOutlined />}>
                          保存成绩
                        </Button>
                        <Button onClick={() => {
                          form.resetFields()
                          setSelectedStudent(null)
                        }}>
                          取消
                        </Button>
                      </Space>
                    </Form.Item>
                  </Form>
                ) : (
                  <div style={{ 
                    textAlign: 'center', 
                    padding: '48px 0', 
                    color: '#999',
                    border: '1px dashed #d9d9d9',
                    borderRadius: '8px'
                  }}>
                    <p>请从左侧选择一个学生开始批改</p>
                    <p style={{ fontSize: '14px', marginTop: 8 }}>点击学生列表中的学生卡片开始批改</p>
                  </div>
                )}
              </Card>

              {/* 已批改学生列表 */}
              <Card title="已批改学生">
                <Table
                  columns={getGradedColumns()}
                  dataSource={gradedStudents}
                  rowKey="id"
                  pagination={{ pageSize: 8 }}
                  onRow={(record) => ({
                    onClick: () => handleStudentSelect(record),
                    className: selectedStudent?.id === record.id ? 'ant-table-row-selected' : '',
                  })}
                  rowClassName={(record) => 
                    selectedStudent?.id === record.id ? 'ant-table-row-selected' : ''
                  }
                />
              </Card>
            </Content>
          </Layout>
        </>
      ) : (
        <div style={{ textAlign: 'center', padding: '48px 0', color: '#999' }}>
          <p>作业不存在或已被删除</p>
        </div>
      )}
    </div>
  )
}

export default AssignmentGrading