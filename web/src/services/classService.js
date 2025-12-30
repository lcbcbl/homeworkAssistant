// 班级服务
import { get, post, put, del } from './api'

export const classService = {
  // 获取班级列表
  getClassList: async () => {
    return get('/classes')
  },

  // 创建班级
  createClass: async (classData) => {
    return post('/classes', classData)
  },

  // 获取班级详情
  getClassDetail: async (classId) => {
    return get(`/classes/${classId}`)
  },

  // 更新班级
  updateClass: async (classId, classData) => {
    return put(`/classes/${classId}`, classData)
  },

  // 删除班级
  deleteClass: async (classId) => {
    return del(`/classes/${classId}`)
  }
}