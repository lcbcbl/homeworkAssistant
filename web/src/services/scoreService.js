// 成绩服务
import { get, post, put, del } from './api'

export const scoreService = {
  // 获取作业成绩列表
  getAssignmentScores: async (assignmentId) => {
    return get(`/scores/assignment/${assignmentId}`)
  },

  // 创建成绩
  createScore: async (scoreData) => {
    return post('/scores', scoreData)
  },

  // 更新成绩
  updateScore: async (scoreId, scoreData) => {
    return put(`/scores/${scoreId}`, scoreData)
  },

  // 批量创建成绩
  batchCreateScores: async (scores) => {
    return post('/scores/batch', { scores })
  }
}