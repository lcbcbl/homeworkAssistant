// 统计服务
import { get } from './api'

export const statisticService = {
  // 获取班级统计数据
  getClassStatistics: async (classId) => {
    return get(`/statistics/class/${classId}`)
  },

  // 获取学生统计数据
  getStudentStatistics: async (studentId) => {
    return get(`/statistics/student/${studentId}`)
  },

  // 获取作业统计数据
  getAssignmentStatistics: async (assignmentId) => {
    return get(`/statistics/assignment/${assignmentId}`)
  }
}