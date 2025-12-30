import React from 'react'
import { Button, Card, Input, Space, Row, Col, Tag } from 'antd'
import { SearchOutlined, PlusOutlined, FileTextOutlined, EyeOutlined } from '@ant-design/icons'
import { Link } from 'react-router-dom'

const { Search } = Input

// 模拟数据
const classes = [
  {
    id: 1,
    name: '高一(1)班',
    description: '高中一年级第一个班',
    studentCount: 45,
    assignmentCount: 20,
    status: 'active',
    subjects: ['数学', '物理']
  },
  {
    id: 2,
    name: '高一(2)班',
    description: '高中一年级第二个班',
    studentCount: 42,
    assignmentCount: 18,
    status: 'active',
    subjects: ['数学']
  },
  {
    id: 3,
    name: '高二(1)班',
    description: '高中二年级第一个班',
    studentCount: 40,
    assignmentCount: 25,
    status: 'active',
    subjects: ['物理', '化学']
  },
  {
    id: 4,
    name: '高二(2)班',
    description: '高中二年级第二个班',
    studentCount: 38,
    assignmentCount: 22,
    status: 'active',
    subjects: ['化学']
  }
]

function ClassList() {
  const handleSearch = (value) => {
    console.log(value)
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <h2>班级列表</h2>
        <Space>
          <Search
            placeholder="搜索班级"
            allowClear
            enterButton={<SearchOutlined />}
            onSearch={handleSearch}
            size="middle"
            style={{ width: 300 }}
          />
          <Button type="primary" icon={<PlusOutlined />}>
            <Link to="/classes/create">添加班级</Link>
          </Button>
        </Space>
      </div>

      <Card>
        <Row gutter={[16, 16]}>
          {classes.map((item) => (
            <Col xs={24} sm={12} md={8} lg={6} key={item.id}>
              <Card
                hoverable
                style={{ borderRadius: '8px', boxShadow: '0 2px 8px rgba(0, 0, 0, 0.08)' }}
                actions={[
                  <Button type="link" size="small" icon={<EyeOutlined />}>
                    <Link to={`/classes/${item.id}`}>查看详情</Link>
                  </Button>,
                  <Button type="link" size="small" icon={<FileTextOutlined />}>
                    <Link to={`/assignments/create?classId=${item.id}`}>布置作业</Link>
                  </Button>
                ]}
              >
                <Card.Meta
                  title={
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <span>{item.name}</span>
                      <Tag color="green">{item.status === 'active' ? '活跃' : '禁用'}</Tag>
                    </div>
                  }
                  description={
                    <div>
                      <p style={{ margin: '4px 0', color: '#6b7280' }}>{item.description}</p>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '8px' }}>
                        <span style={{ color: '#6b7280', fontSize: '14px' }}>学生人数: {item.studentCount}</span>
                        <span style={{ color: '#6b7280', fontSize: '14px' }}>作业数: {item.assignmentCount}</span>
                      </div>
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: '4px' }}>
                        {item.subjects.map((subject, index) => (
                          <Tag key={index} size="small" color="blue">
                            {subject}
                          </Tag>
                        ))}
                      </div>
                    </div>
                  }
                />
              </Card>
            </Col>
          ))}
        </Row>
      </Card>
    </div>
  )
}

export default ClassList