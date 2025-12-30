import { Button, Card, Form, Input, Select } from 'antd'
import { LeftOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'

const { Option } = Select

function Share() {
  const navigate = useNavigate()
  const onFinish = (values) => {
    console.log('Success:', values)
  }

  return (
    <div>
      <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: 24 }}>
        <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
        <h2 style={{ margin: 0 }}>结果分享</h2>
      </div>

      <Card style={{ marginBottom: '20px', maxWidth: 600 }}>
        <h3>创建分享</h3>
        <Form
          name="share"
          onFinish={onFinish}
          autoComplete="off"
        >
          <Form.Item
            label="作业选择"
            name="assignmentId"
            rules={[{ required: true, message: '请选择作业!' }]}
          >
            <Select>
              <Option value="1">数学作业1</Option>
              <Option value="2">语文作业1</Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="分享类型"
            name="shareType"
            rules={[{ required: true, message: '请选择分享类型!' }]}
          >
            <Select>
              <Option value="group">群组分享</Option>
              <Option value="individual">个人分享</Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="分享内容"
            name="shareContent"
            rules={[{ required: true, message: '请选择分享内容!' }]}
          >
            <Select mode="multiple">
              <Option value="scores">学生成绩</Option>
              <Option value="statistics">统计数据</Option>
              <Option value="comments">评语</Option>
            </Select>
          </Form.Item>

          <Form.Item
            label="有效期"
            name="expiresAt"
            rules={[{ required: true, message: '请选择有效期!' }]}
          >
            <Input type="date" />
          </Form.Item>

          <Form.Item>
            <Button type="primary" htmlType="submit">
              生成分享链接
            </Button>
          </Form.Item>
        </Form>
      </Card>

      <Card>
        <h3>分享记录</h3>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid #e8e8e8' }}>
              <th style={{ padding: '12px', textAlign: 'left' }}>作业名称</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>分享类型</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>分享链接</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>分享时间</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>有效期</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>访问次数</th>
              <th style={{ padding: '12px', textAlign: 'left' }}>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr style={{ borderBottom: '1px solid #e8e8e8' }}>
              <td style={{ padding: '12px' }}>数学作业1</td>
              <td style={{ padding: '12px' }}>群组分享</td>
              <td style={{ padding: '12px' }}>https://example.com/share/abc123</td>
              <td style={{ padding: '12px' }}>2024-01-01 10:00</td>
              <td style={{ padding: '12px' }}>2024-01-10 23:59</td>
              <td style={{ padding: '12px' }}>15</td>
              <td style={{ padding: '12px' }}>
                <a href="#">查看</a> | <a href="#">删除</a>
              </td>
            </tr>
          </tbody>
        </table>
      </Card>
    </div>
  )
}

export default Share