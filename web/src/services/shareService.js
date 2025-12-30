// 分享服务
import { get, post, put, del } from './api'

export const shareService = {
  // 创建分享
  createShare: async (shareData) => {
    return post('/shares', shareData)
  },

  // 获取分享内容
  getShareContent: async (shareCode) => {
    return get(`/shares/${shareCode}`)
  },

  // 获取分享记录
  getShareList: async () => {
    return get('/shares')
  },

  // 删除分享
  deleteShare: async (shareId) => {
    return del(`/shares/${shareId}`)
  }
}   