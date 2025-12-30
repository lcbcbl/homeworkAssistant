// 学生服务
import { get, post, put, del } from './api'

export const studentService = {
  // 获取班级学生列表
  getClassStudents: async (classId) => {
    return get(`/students/class/${classId}`)
  },

  // 创建学生（别名：addStudent）
  createStudent: async (studentData) => {
    // 将classId转换为class_id，匹配后端期望，并转换为数字类型
    const data = {
      ...studentData,
      class_id: Number(studentData.classId),
    }
    delete data.classId
    return post('/students', data)
  },
  
  // 添加学生（与createStudent功能相同，为了代码可读性）
  addStudent: async (studentData) => {
    // 将classId转换为class_id，匹配后端期望，并转换为数字类型
    const data = {
      ...studentData,
      class_id: Number(studentData.classId),
    }
    delete data.classId
    return post('/students', data)
  },

  // 批量添加学生
  batchAddStudents: async (data) => {
    // 将classId转换为class_id，匹配后端期望，并转换为数字类型
    const reqData = {
      ...data,
      class_id: Number(data.classId),
    }
    delete reqData.classId
    return post('/students/batch', reqData)
  },

  // 获取学生详情
  getStudentDetail: async (studentId) => {
    return get(`/students/${studentId}`)
  },

  // 更新学生
  updateStudent: async (studentId, studentData) => {
    // 将classId转换为class_id，匹配后端期望，并转换为数字类型
    const data = {
      ...studentData,
      class_id: Number(studentData.classId),
    }
    delete data.classId
    return put(`/students/${studentId}`, data)
  },

  // 删除学生
  deleteStudent: async (studentId) => {
    return del(`/students/${studentId}`)
  }
}