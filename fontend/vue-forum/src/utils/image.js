/**
 * 将头像 URL 转换为完整的绝对路径
 * @param {string} avatarUrl - 头像 URL（可能是相对路径或绝对路径）
 * @returns {string} 完整的绝对路径
 */
export const getAvatarUrl = (avatarUrl) => {
  if (!avatarUrl) {
    return 'https://cube.elemecdn.com/3/7c/3ea6beec64369c2642b92c6726f1epng.png'
  }

  // 如果已经是完整的 URL（以 http:// 或 https:// 开头），直接返回
  if (avatarUrl.startsWith('http://') || avatarUrl.startsWith('https://')) {
    return avatarUrl
  }

  // 如果是相对路径（以 / 开头），拼接后端基础 URL
  // 注意：后端返回 /avatars/filename，但静态文件服务路径是 /uploads
  // 所以需要拼接成 /uploads/avatars/filename
  const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

  // 如果路径以 /avatars/ 开头，需要添加 /uploads 前缀
  if (avatarUrl.startsWith('/avatars/')) {
    return `${baseURL}/uploads${avatarUrl}`
  }

  // 其他情况直接拼接
  return `${baseURL}${avatarUrl}`
}