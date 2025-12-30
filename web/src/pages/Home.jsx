import React, { useState, useEffect } from 'react'
import { Card, Row, Col, Button, Input, Space, Tag, message, Modal, Popconfirm } from 'antd'
import { PlusOutlined, SearchOutlined, FileTextOutlined, DeleteOutlined, EyeOutlined } from '@ant-design/icons'
import { Link, useNavigate } from 'react-router-dom'
import { classService } from '../services/classService'
import { assignmentService } from '../services/assignmentService'

const { Search } = Input

function Home() {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [classes, setClasses] = useState([])
  const [pendingAssignments, setPendingAssignments] = useState([])
  
  // 获取班级列表
  useEffect(() => {
    const fetchClasses = async () => {
      try {
        const response = await classService.getClassList()
        // 检查API返回格式，通常会有code、message和data字段
        if (response.code === 200) {
          setClasses(response.data || [])
        } else {
          throw new Error(response.message || '获取班级列表失败')
        }
      } catch (error) {
        console.error('Failed to fetch classes:', error)
        message.error('获取班级列表失败')
      }
    }
    
    fetchClasses()
  }, [])
  
  // 获取待批改作业
  useEffect(() => {
    const fetchPendingAssignments = async () => {
      console.log('开始获取待批改作业...')
      try {
        // 调用API获取待批改作业
        console.log('调用assignmentService.getPendingAssignments()')
        const response = await assignmentService.getPendingAssignments()
        console.log('API响应:', response)
        if (response.code === 200) {
          console.log('待批改作业数据:', response.data)
          setPendingAssignments(response.data || [])
        } else {
          console.error('API返回错误:', response)
          throw new Error(response.message || '获取待批改作业失败')
        }
      } catch (error) {
        console.error('Failed to fetch pending assignments:', error)
        message.error('获取待批改作业失败')
      }
    }
    
    fetchPendingAssignments()
  }, [])

  // 处理删除班级
  const handleDeleteClass = (classId, className) => {
    Modal.confirm({
      title: '确认删除',
      content: `确定要删除班级 "${className}" 吗？此操作不可恢复！`,
      okText: '确定',
      okType: 'danger',
      cancelText: '取消',
      onOk: async () => {
        setLoading(true)
        try {
          // 调用API删除班级
          await classService.deleteClass(classId)
          // 更新班级列表
          setClasses(classes.filter(cls => cls.id !== classId))
          message.success('班级删除成功')
        } catch (error) {
          console.error('Delete class error:', error)
          message.error('班级删除失败')
        } finally {
          setLoading(false)
        }
      }
    })
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <h1 style={{ margin: 0 }}>欢迎回来</h1>
      </div>

      {/* 左右布局 */}
      <Row gutter={[24, 0]} style={{ minHeight: 'calc(100vh - 200px)' }}>
        {/* 左侧：我的班级 */}
        <Col span={12}>
          <Card 
            title={
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span>我的班级</span>
                <Button type="default" size="middle" icon={<PlusOutlined />}>
                  <Link to="/classes/create">添加班级</Link>
                </Button>
              </div>
            }
            style={{ height: '100%', display: 'flex', flexDirection: 'column' }}
          >
            <Row gutter={[16, 16]}>
              {classes.map(item => (
                <Col xs={24} sm={12} md={24} key={item.id}>
                  <Card
                    hoverable
                    style={{ borderRadius: '8px' }}
                    actions={[
                      <Button type="link" size="small" icon={<EyeOutlined />}>
                        <Link to={`/classes/${item.id}`}>查看详情</Link>
                      </Button>,
                      <Button type="link" size="small" icon={<FileTextOutlined />}>
                        <Link to={`/assignments/create?classId=${item.id}`}>布置作业</Link>
                      </Button>,
                      <Popconfirm
                        title="确认删除"
                        description={`确定要删除班级 "${item.name}" 吗？此操作不可恢复！`}
                        okText="确定"
                        okType="danger"
                        cancelText="取消"
                        onConfirm={() => handleDeleteClass(item.id, item.name)}
                      >
                        <Button type="link" size="small" danger icon={<DeleteOutlined />}>
                          删除
                        </Button>
                      </Popconfirm>
                    ]}
                  >
                    <Card.Meta
                      title={item.name}
                      description={
                        <div>
                          <p style={{ margin: '4px 0' }}>{item.description || '-'}</p>
                          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '8px' }}>
                            <div style={{ display: 'flex', gap: '4px', flexWrap: 'wrap' }}>
                              {(item.subjects || []).map((subject, index) => (
                                <Tag key={index} color="blue" size="small">
                                  {subject}
                                </Tag>
                              ))}
                            </div>
                            <span style={{ color: '#6b7280', fontSize: '14px' }}>{item.studentCount || 0}名学生</span>
                          </div>
                        </div>
                      }
                    />
                  </Card>
                </Col>
              ))}
            </Row>
          </Card>
        </Col>
        
        {/* 右侧：待批改作业 */}
        <Col span={12}>
          <Card 
            title={
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                <span>待批改作业</span>
                <Button type="primary" size="middle" icon={<PlusOutlined />}>
                  <Link to="/assignments/create">创建新作业</Link>
                </Button>
              </div>
            }
            style={{ height: '100%', display: 'flex', flexDirection: 'column' }}
          >
            <Space direction="vertical" style={{ width: '100%', flex: 1 }}>
              {pendingAssignments.map(item => (
                <div
                  key={item.id}
                  style={{
                    marginBottom: '12px',
                    cursor: 'pointer'
                  }}
                >
                  <Card 
                    size="small" 
                    style={{ 
                      display: 'flex', 
                      justifyContent: 'space-between', 
                      alignItems: 'center',
                      transition: 'all 0.3s ease',
                      border: '1px solid #f0f0f0',
                      borderRadius: '8px',
                      boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)',
                      backgroundColor: '#ffffff'
                    }}
                    hoverable={false}
                    bodyStyle={{ padding: '16px' }}
                    onMouseEnter={(e) => {
                      // 添加hover样式
                      e.currentTarget.style.boxShadow = '0 4px 12px rgba(0, 0, 0, 0.15)';
                      e.currentTarget.style.backgroundColor = '#fafafa';
                      e.currentTarget.style.borderColor = '#e0e0e0';
                      // 显示开始批改提示和操作按钮
                      const actionDiv = e.currentTarget.querySelector('.grading-action');
                      const deleteBtn = e.currentTarget.querySelector('.delete-btn');
                      if (actionDiv) {
                        actionDiv.style.opacity = '1';
                      }
                      if (deleteBtn) {
                        deleteBtn.style.opacity = '1';
                      }
                    }}
                    onMouseLeave={(e) => {
                      // 恢复默认样式
                      e.currentTarget.style.boxShadow = '0 2px 8px rgba(0, 0, 0, 0.06)';
                      e.currentTarget.style.backgroundColor = '#ffffff';
                      e.currentTarget.style.borderColor = '#f0f0f0';
                      // 隐藏开始批改提示和操作按钮
                      const actionDiv = e.currentTarget.querySelector('.grading-action');
                      const deleteBtn = e.currentTarget.querySelector('.delete-btn');
                      if (actionDiv) {
                        actionDiv.style.opacity = '0';
                      }
                      if (deleteBtn) {
                        deleteBtn.style.opacity = '0';
                      }
                    }}
                  >
                    <div 
                      style={{ flex: 1 }}
                      onClick={() => navigate(`/assignments/${item.id}/grading`)}
                    >
                      <div style={{ fontWeight: '600' }}>{item.title}</div>
                      <div style={{ color: '#6b7280', fontSize: '14px' }}>
                        {item.className} - 待批改: {item.pendingCount}/{item.totalCount}
                      </div>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                      <div 
                        className="grading-action"
                        style={{
                          padding: '0 8px',
                          color: '#1890ff',
                          fontSize: '14px',
                          display: 'flex',
                          alignItems: 'center',
                          gap: '4px',
                          opacity: 0,
                          transition: 'opacity 0.3s ease',
                          whiteSpace: 'nowrap',
                          cursor: 'pointer'
                        }}
                        onClick={() => navigate(`/assignments/${item.id}/grading`)}
                      >
                        <FileTextOutlined />
                        开始批改
                      </div>
                      <Button
                        className="delete-btn"
                        type="text"
                        danger
                        size="small"
                        icon={<DeleteOutlined />}
                        style={{
                          opacity: 0,
                          transition: 'opacity 0.3s ease',
                          padding: '0 8px',
                          margin: 0
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          Modal.confirm({
                            title: '确认删除',
                            content: `确定要删除作业 "${item.title}" 吗？此操作不可恢复！`,
                            okText: '确定',
                            okType: 'danger',
                            cancelText: '取消',
                            onOk: async () => {
                              try {
                                await assignmentService.deleteAssignment(item.id);
                                // 从列表中移除删除的作业
                                setPendingAssignments(pendingAssignments.filter(assignment => assignment.id !== item.id));
                                message.success('作业删除成功');
                              } catch (error) {
                                console.error('Delete assignment error:', error);
                                message.error('作业删除失败');
                              }
                            }
                          });
                        }}
                      />
                    </div>
                  </Card>
                </div>
              ))}
              {pendingAssignments.length === 0 && (
                <div style={{ textAlign: 'center', padding: '24px', color: '#6b7280' }}>
                  暂无待批改作业
                </div>
              )}
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

export default Home