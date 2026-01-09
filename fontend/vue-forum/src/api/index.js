import request from '@/utils/request'

export default {
  // Auth
  register: (data) => request.post('/auth/register', data),
  login: (data) => request.post('/auth/login', data),

  // User
  getProfile: () => request.get('/users/profile'),
  updateProfile: (data) => request.put('/users/profile', data),
  uploadAvatar: (file) => {
    const formData = new FormData()
    formData.append('avatar', file)
    return request.post('/users/avatar', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },
  getUserStats: (id) => request.get(`/users/${id}/stats`),
  getUserPosts: (id, params) => request.get(`/users/${id}/posts`, { params }),

  // Topic
  getTopics: () => request.get('/topics'),
  getTopicDetail: (id) => request.get(`/topics/${id}`),
  getTopicPosts: (id, params) => request.get(`/topics/${id}/posts`, { params }),
  createTopic: (data) => request.post('/topics', data),
  updateTopic: (id, data) => request.put(`/topics/${id}`, data),
  deleteTopic: (id) => request.delete(`/topics/${id}`),

  // Post
  getPosts: (params) => request.get('/posts', { params }),
  getPostDetail: (id) => request.get(`/posts/${id}`),
  createPost: (data) => request.post('/posts', data),
  updatePost: (id, data) => request.put(`/posts/${id}`, data),
  deletePost: (id) => request.delete(`/posts/${id}`),

  // Reply
  getReplies: (postId) => request.get(`/posts/${postId}/replies`),
  createReply: (data) => request.post('/replies', data), // post_id, content
  createNestedReply: (parentId, data) => request.post(`/replies/${parentId}`, data),
  deleteReply: (id) => request.delete(`/replies/${id}`),

  // Vote
  vote: (data) => request.post('/votes', data),
  getVoteStats: (targetId, type) => request.get(`/votes/${targetId}?type=${type}`),
  cancelVote: (targetId, type) => request.delete(`/votes/${targetId}?type=${type}`)
}