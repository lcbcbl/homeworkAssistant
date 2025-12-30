// 作业服务
import { get, post, put, del } from './api'

export const assignmentService = {
  // 获取班级作业列表
  getClassAssignments: async (classId) => {
    return get(`/assignments/class/${classId}`)
  },

  // 创建作业
  createAssignment: async (assignmentData) => {
    return post('/assignments', assignmentData)
  },

  // 获取作业详情
  getAssignmentDetail: async (assignmentId) => {
    return get(`/assignments/${assignmentId}`)
  },

  // 更新作业
  updateAssignment: async (assignmentId, assignmentData) => {
    return put(`/assignments/${assignmentId}`, assignmentData)
  },

  // 更新作业状态
  updateAssignmentStatus: async (assignmentId, status) => {
    return put(`/assignments/${assignmentId}/status`, { status })
  },

  // 删除作业
  deleteAssignment: async (assignmentId) => {
    return del(`/assignments/${assignmentId}`)
  },

  // 获取待批改作业列表
  getPendingAssignments: async () => {
    return get('/assignments/pending')
  }
}