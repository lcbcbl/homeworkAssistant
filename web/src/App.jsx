import { BrowserRouter as Router, Route, Routes, Link, Navigate, useLocation } from 'react-router-dom'
import { Layout, Menu, Button, Avatar, Dropdown } from 'antd'
import { HomeOutlined, BookOutlined, FileTextOutlined, BarChartOutlined, ShareAltOutlined, SettingOutlined, PlusOutlined, UserOutlined } from '@ant-design/icons'
import { useState, useEffect } from 'react'

import Login from './pages/Login'
import Home from './pages/Home'

import ClassDetail from './pages/ClassDetail'
import AssignmentGrading from './pages/AssignmentGrading'
import Statistics from './pages/Statistics'
import Share from './pages/Share'
import ClassCreate from './pages/ClassCreate'
import AssignmentCreate from './pages/AssignmentCreate'
import { authService } from './services/authService'

const { Header, Content, Footer } = Layout
const { Item, SubMenu } = Menu

// 受保护的路由组件
function ProtectedRoute({ children }) {
  const isAuthenticated = authService.isAuthenticated()
  const location = useLocation()
  
  if (!isAuthenticated) {
    return <Navigate to="/login" state={{ from: location }} replace />
  }
  
  return children
}

// 主应用组件
// 主应用组件 - 包含导航布局
function MainApp() {
  const [currentUser, setCurrentUser] = useState(null)
  const location = useLocation()
  const currentPath = location.pathname
  
  // 获取当前用户信息
  useEffect(() => {
    const user = authService.getCurrentUser()
    if (user) {
      setCurrentUser(user)
    }
  }, [])
  
  // 处理登出
  const handleLogout = async () => {
    try {
      await authService.logout()
      window.location.reload()
    } catch (error) {
      console.error('Logout failed:', error)
      window.location.reload()
    }
  }
  
  // 用户菜单
  const userMenu = (
    <Menu>
      <Menu.Item key="profile">
        <UserOutlined /> 个人中心
      </Menu.Item>
      <Menu.Item key="settings">
        <SettingOutlined /> 设置
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item key="logout" danger onClick={handleLogout}>
        退出登录
      </Menu.Item>
    </Menu>
  )
  
  return (
    <Layout style={{ minHeight: '100vh' }}>
      {/* 顶部导航栏 */}
      <Header style={{ 
        background: '#ffffff', 
        padding: '0 24px', 
        borderBottom: '1px solid #f0f0f0',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
          {/* Logo和标题 */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
            <HomeOutlined style={{ fontSize: '24px', color: '#1E88E5' }} />
            <h1 style={{ margin: 0, color: '#1E88E5', fontSize: '20px', fontWeight: '600' }}>
              作业批改系统
            </h1>
          </div>
          
          {/* 主导航菜单 */}
          <Menu 
            mode="horizontal" 
            selectedKeys={[currentPath]} 
            style={{ 
              flex: 1, 
              borderBottom: 'none',
              minWidth: 0
            }}
          >
            <Menu.Item key="/" icon={<HomeOutlined />}>
              <Link to="/">首页</Link>
            </Menu.Item>
            <Menu.Item key="/statistics" icon={<BarChartOutlined />}>
              <Link to="/statistics">统计分析</Link>
            </Menu.Item>
            <Menu.Item key="/share" icon={<ShareAltOutlined />}>
              <Link to="/share">结果分享</Link>
            </Menu.Item>
          </Menu>
        </div>
        
        {/* 右侧操作区 */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          {/* 用户信息下拉菜单 */}
          {currentUser && (
            <Dropdown overlay={userMenu} trigger={['click']}>
              <div style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer', padding: '4px 8px', borderRadius: '4px', '&:hover': { backgroundColor: '#f5f5f5' } }}>
                <Avatar icon={<UserOutlined />} />
                <span style={{ fontWeight: '500' }}>{currentUser.username}</span>
              </div>
            </Dropdown>
          )}
        </div>
      </Header>
      
      {/* 主内容区 */}
      <Content
        style={{
          margin: '24px',
          padding: 24,
          background: '#ffffff',
          borderRadius: '8px',
          boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)'
        }}
      >
        <Routes>
          <Route 
            path="/" 
            element={<Home />} 
          />

          <Route 
            path="/classes/create" 
            element={<ClassCreate />} 
          />
          <Route 
            path="/classes/:id" 
            element={<ClassDetail />} 
          />
          <Route 
            path="/assignments/:id/grading" 
            element={<AssignmentGrading />} 
          />
          <Route 
            path="/assignments/create" 
            element={<AssignmentCreate />} 
          />
          <Route 
            path="/statistics" 
            element={<Statistics />} 
          />
          <Route 
            path="/share" 
            element={<Share />} 
          />
          <Route path="/*" element={<Navigate to="/" replace />} />
        </Routes>
      </Content>
      
      {/* 页脚 */}
      <Footer style={{ 
        textAlign: 'center', 
        background: '#ffffff',
        borderTop: '1px solid #f0f0f0',
        color: '#666666',
        fontSize: '14px'
      }}>
        作业批改系统 ©2024 Created by TraeAI | 高效、便捷的作业管理解决方案
      </Footer>
    </Layout>
  )
}

function App() {
  return (
    <Router>
      <Routes>
        {/* 登录路由直接渲染，不经过导航布局 */}
        <Route path="/login" element={<Login />} />
        
        {/* 其他路由都需要经过导航布局，并且受保护 */}
        <Route 
          path="/*" 
          element={
            <ProtectedRoute>
              <MainApp />
            </ProtectedRoute>
          } 
        />
      </Routes>
    </Router>
  )
}

export default App