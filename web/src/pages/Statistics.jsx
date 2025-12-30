import { Card, Select, Button } from 'antd'
import { LeftOutlined } from '@ant-design/icons'
import { useNavigate } from 'react-router-dom'

const { Option } = Select

function Statistics() {
  const navigate = useNavigate()
  const handleChange = (value) => {
    console.log(value)
  }

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <Button icon={<LeftOutlined />} onClick={() => navigate(-1)} type="text">返回</Button>
          <h2 style={{ margin: 0 }}>数据统计</h2>
        </div>
        <Select
          defaultValue="class"
          style={{ width: 120 }}
          onChange={handleChange}
        >
          <Option value="class">按班级</Option>
          <Option value="student">按学生</Option>
          <Option value="assignment">按作业</Option>
        </Select>
      </div>

      <div style={{ display: 'flex', gap: '20px', marginBottom: '20px' }}>
        <Card style={{ flex: 1 }}>
          <h4>平均分</h4>
          <p style={{ fontSize: '24px', fontWeight: 'bold' }}>85.5</p>
        </Card>
        <Card style={{ flex: 1 }}>
          <h4>完成率</h4>
          <p style={{ fontSize: '24px', fontWeight: 'bold' }}>92%</p>
        </Card>
        <Card style={{ flex: 1 }}>
          <h4>最高分</h4>
          <p style={{ fontSize: '24px', fontWeight: 'bold' }}>98</p>
        </Card>
        <Card style={{ flex: 1 }}>
          <h4>最低分</h4>
          <p style={{ fontSize: '24px', fontWeight: 'bold' }}>60</p>
        </Card>
      </div>

      <div style={{ display: 'flex', gap: '20px', marginBottom: '20px' }}>
        <Card style={{ flex: 1 }}>
          <h4>平均分趋势</h4>
          <div style={{ height: '300px', background: '#f0f2f5', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
            平均分趋势图占位
          </div>
        </Card>
        <Card style={{ flex: 1 }}>
          <h4>成绩分布</h4>
          <div style={{ height: '300px', background: '#f0f2f5', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
            成绩分布图占位
          </div>
        </Card>
      </div>

      <Card>
        <h4>完成率分析</h4>
        <div style={{ height: '300px', background: '#f0f2f5', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
          完成率分析图占位
        </div>
      </Card>
    </div>
  )
}

export default Statistics