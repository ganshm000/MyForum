<template>
  <div class="profile-page">
    <el-card>
      <template #header>
        <div class="header">
          <span>个人资料</span>
          <el-button type="primary" size="small" @click="saveProfile">保存修改</el-button>
        </div>
      </template>
      <el-form label-width="100px">
        <el-form-item label="头像">
          <div class="avatar-section">
            <div class="avatar-upload">
              <el-upload
                name="avatar"
                :action="uploadUrl"
                :headers="uploadHeaders"
                :before-upload="beforeUpload"
                :on-success="handleUploadSuccess"
                :on-error="handleUploadError"
                :show-file-list="false"
                accept="image/*"
              >
                <el-button type="primary" :loading="uploading">
                  {{ uploading ? '上传中...' : '上传头像' }}
                </el-button>
              </el-upload>
              <span class="upload-tip">支持 jpg、png、gif、webp 格式，最大 5MB</span>
            </div>
            <div class="avatar-preview" v-if="form.avatar">
              <el-avatar :size="120" :src="fullAvatarUrl" />
            </div>
          </div>
        </el-form-item>
        <el-form-item label="头像URL">
          <el-input v-model="form.avatar" placeholder="或输入头像链接" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="form.username" disabled />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" disabled />
        </el-form-item>
        <el-form-item label="个人简介">
          <el-input v-model="form.bio" type="textarea" :rows="4" />
        </el-form-item>
      </el-form>
      
      <el-divider content-position="left">统计数据</el-divider>
      <el-descriptions border>
        <el-descriptions-item label="获赞">{{ form.up_votes }}</el-descriptions-item>
        <el-descriptions-item label="被踩">{{ form.down_votes }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useUserStore } from '@/stores/user'
import api from '@/api'
import { ElMessage } from 'element-plus'
import { getAvatarUrl } from '@/utils/image'

const store = useUserStore()
const form = ref({ ...store.userInfo })
const uploading = ref(false)

// 计算属性：获取完整的头像 URL
const fullAvatarUrl = computed(() => getAvatarUrl(form.value.avatar))

// 上传配置
const uploadUrl = computed(() => {
  return `${import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'}/api/v1/users/avatar`
})

const uploadHeaders = computed(() => {
  return {
    Authorization: `Bearer ${store.token}`
  }
})

onMounted(async () => {
  await store.fetchProfile() // 更新 store 中的用户信息
  form.value = { ...store.userInfo } // 同步到表单
  console.log(form.value)
})

// 上传前验证
const beforeUpload = (file) => {
  const isImage = file.type.startsWith('image/')
  const isLt5M = file.size / 1024 / 1024 < 5

  if (!isImage) {
    ElMessage.error('只能上传图片文件！')
    return false
  }
  if (!isLt5M) {
    ElMessage.error('上传图片大小不能超过 5MB！')
    return false
  }

  uploading.value = true
  return true
}

// 上传成功
const handleUploadSuccess = async (response) => {
  uploading.value = false
  if (response.code === 200) {
    form.value.avatar = response.data.avatar
    ElMessage.success('头像上传成功')
    // 更新 store 中的用户信息，确保 navbar 显示最新头像
    await store.fetchProfile()
  } else {
    ElMessage.error(response.message || '头像上传失败')
  }
}

// 上传失败
const handleUploadError = (error) => {
  uploading.value = false
  ElMessage.error('头像上传失败，请重试')
  console.error('Upload error:', error)
}

const saveProfile = async () => {
  try {
    console.log('this is try to updateProfile',{ avatar: form.value.avatar, bio: form.value.bio })
    await api.updateProfile({ avatar: form.value.avatar, bio: form.value.bio })
    console.log('this is try to updateProfile',{ avatar: form.value.avatar, bio: form.value.bio })
    ElMessage.success('更新成功')
    await store.fetchProfile() // 更新 Store
    form.value = { ...store.userInfo } // 同步到表单
  } catch (e) {}
}
</script>

<style scoped>
.profile-page {
  max-width: 800px;
  margin: 0 auto;
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.avatar-section {
  display: flex;
  align-items: center;
  gap: 30px;
}

.avatar-upload {
  flex: 1;
}

.avatar-upload :deep(.el-upload) {
  display: block;
}

.upload-tip {
  display: block;
  margin-top: 8px;
  font-size: 12px;
  color: #909399;
}

.avatar-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 120px;
  height: 120px;
  border-radius: 50%;
  overflow: hidden;
  border: 2px solid #dcdfe6;
}

.avatar-preview :deep(.el-avatar) {
  width: 100%;
  height: 100%;
}
</style>