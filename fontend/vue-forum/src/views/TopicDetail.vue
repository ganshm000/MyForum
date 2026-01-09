<template>
  <div v-loading="loading" class="topic-detail-page">
    <!-- 话题头部信息 -->
    <el-card v-if="topic" class="topic-header" shadow="never">
      <div class="header-content">
        <div class="info">
          <h1>{{ topic.name }}</h1>
          <p class="desc">{{ topic.description || '暂无描述' }}</p>
          <div class="meta">
            <span class="creator-info">
              <el-icon><User /></el-icon> 创建者:
              <el-avatar :size="24" :src="creatorAvatarUrl" class="creator-avatar">
                {{ topic.creator?.username?.charAt(0) }}
              </el-avatar>
              {{ topic.creator?.username }}
            </span>
            <span><el-icon><Timer /></el-icon> 创建于: {{ formatDate(topic.created_at) }}</span>
            <span><el-icon><Document /></el-icon> {{ topic.post_count }} 篇帖子</span>
          </div>
        </div>
        <div class="actions" v-if="isCreator">
          <el-button type="primary" plain size="small" @click="handleEdit">编辑话题</el-button>
          <el-button type="danger" plain size="small" @click="handleDelete">删除话题</el-button>
        </div>
      </div>
    </el-card>

    <!-- 帖子列表区域 -->
    <div class="posts-section">
      <div class="filter-bar">
        <div class="tabs">
          <span 
            :class="{ active: sortBy === 'time' }" 
            @click="changeSort('time')"
          >最新发布</span>
          <el-divider direction="vertical" />
          <span 
            :class="{ active: sortBy === 'hot' }" 
            @click="changeSort('hot')"
          >热门讨论</span>
        </div>
        <el-button type="primary" @click="goToCreatePost">
          <el-icon style="margin-right: 4px"><EditPen /></el-icon> 发布帖子
        </el-button>
      </div>

      <!-- 帖子列表 -->
      <div class="post-list" v-if="topic && posts.length">
        <el-card 
          v-for="post in posts" 
          :key="post.id" 
          class="post-item" 
          shadow="hover"
          @click="$router.push(`/posts/${post.id}`)"
        >
          <div class="post-main">
            <h3 class="post-title">{{ post.title }}</h3>
            <p class="post-preview">{{ post.content.substring(0, 120) }}...</p>
            <div class="post-footer">
              <span class="author">
                <el-avatar :size="20" :src="getPostAuthorAvatar(post)" class="small-avatar">
                  {{ post.author?.username?.charAt(0) }}
                </el-avatar>
                {{ post.author?.username }}
              </span>
              <span class="dot">·</span>
              <span>{{ formatDate(post.created_at) }}</span>
              <div class="stats">
                <span><el-icon><ChatDotRound /></el-icon> {{ post.reply_count }}</span>
                <span><el-icon><CaretTop /></el-icon> {{ post.up_votes }}</span>
              </div>
            </div>
          </div>
        </el-card>
      </div>
      
      <el-empty v-else-if="!loading" description="该话题下暂无帖子，快来发布第一篇吧！" />

      <!-- 分页 -->
      <div class="pagination-container" v-if="posts.length">
        <el-pagination
          background
          layout="prev, pager, next"
          :total="total" 
          v-model:current-page="page"
          :page-size="pageSize"
          @current-change="handlePageChange"
        />
        <!--// 注意：这里需要后端接口支持返回total，如果 /topics/:id/posts 接口只返回list没返回total，可能需要调整-->
      </div>
    </div>

    <!-- 编辑话题对话框 -->
    <el-dialog v-model="editDialogVisible" title="编辑话题">
      <el-form :model="editForm">
        <el-form-item label="话题名称">
          <el-input v-model="editForm.name" />
        </el-form-item>
        <el-form-item label="话题描述">
          <el-input v-model="editForm.description" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import api from '@/api'
import dayjs from 'dayjs'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getAvatarUrl } from '@/utils/image'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(true)
const topic = ref(null)
const posts = ref([])
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const sortBy = ref('time')

// 编辑相关
const editDialogVisible = ref(false)
const editForm = ref({ name: '', description: '' })

// 是否为创建者
const isCreator = computed(() => {
  return userStore.isLoggedIn && topic.value && userStore.userInfo?.id === topic.value.creator_id
})

// 计算属性：获取帖子作者头像的完整 URL
const getPostAuthorAvatar = (post) => getAvatarUrl(post?.author?.avatar)

// 计算属性：获取创建者头像的完整 URL
const creatorAvatarUrl = computed(() => getAvatarUrl(topic.value?.creator?.avatar))

// 获取数据
const loadData = async () => {
  loading.value = true
  const id = route.params.id
  try {
    // 调用获取话题及帖子的接口
    const res = await api.getTopicPosts(id, {
      page: page.value,
      page_size: pageSize.value,
      sort_by: sortBy.value
    })
    
    // 根据 API 规范 4.3，返回的数据结构包含 topic 信息和 posts 数组
    const data = res.data
    
    // 提取话题信息
    topic.value = {
      id: data.id,
      name: data.name,
      description: data.description,
      creator: data.creator,
      creator_id: data.creator_id,
      created_at: data.created_at,
      post_count: (data.posts || []).length
    }
    
    // 提取帖子列表
    posts.value = data.posts || []
    
    total.value = posts.value.length

  } catch (error) {
    if (error.message && error.message.includes('404')) {
      router.push('/404')
    }
  } finally {
    loading.value = false
  }
}

// 监听路由参数变化（例如从话题A跳转到话题B）
watch(
  () => route.params.id,
  (newId) => {
    if (newId) loadData()
  }
)

const handlePageChange = (val) => {
  page.value = val
  loadData()
}

const changeSort = (type) => {
  if (sortBy.value === type) return
  sortBy.value = type
  page.value = 1
  loadData()
}

const goToCreatePost = () => {
  if (!userStore.isLoggedIn) {
    ElMessage.warning('请先登录')
    return router.push('/login')
  }
  // 携带当前 topic_id 跳转，方便 CreatePost 页面自动选中
  // 你需要在 CreatePost.vue 中读取 route.query.topic_id 来实现自动选中
  router.push({ path: '/posts/create', query: { topic_id: topic.value.id } })
}

// 删除话题
const handleDelete = () => {
  ElMessageBox.confirm(
    '确定删除该话题吗？删除后该话题下的所有帖子也将被删除（视后端实现而定）。',
    '危险操作',
    {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'error',
    }
  ).then(async () => {
    try {
      await api.deleteTopic(topic.value.id)
      ElMessage.success('话题已删除')
      router.push('/topics')
    } catch (e) {}
  })
}

// 编辑话题
const handleEdit = () => {
  editForm.value = {
    name: topic.value.name,
    description: topic.value.description
  }
  editDialogVisible.value = true
}

const submitEdit = async () => {
  try {
    await api.updateTopic(topic.value.id, editForm.value)
    ElMessage.success('更新成功')
    editDialogVisible.value = false
    loadData() // 刷新数据
  } catch (e) {}
}

const formatDate = (date) => dayjs(date).format('YYYY-MM-DD')

onMounted(loadData)
</script>

<style scoped>
.topic-detail-page {
  max-width: 1000px;
  margin: 0 auto;
}

.topic-header {
  margin-bottom: 20px;
  background-color: #fff;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.topic-header h1 {
  margin: 0 0 10px 0;
  font-size: 24px;
  color: #333;
}

.topic-header .desc {
  color: #666;
  margin-bottom: 15px;
  line-height: 1.5;
}

.topic-header .meta {
  display: flex;
  gap: 20px;
  color: #999;
  font-size: 13px;
}

.topic-header .meta span {
  display: flex;
  align-items: center;
  gap: 4px;
}

.topic-header .meta .creator-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.creator-avatar {
  background: #c0c4cc;
  margin-left: 4px;
}

.filter-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding: 0 5px;
}

.tabs {
  font-size: 15px;
  color: #666;
}

.tabs span {
  cursor: pointer;
  padding: 5px;
}

.tabs span.active {
  color: #409eff;
  font-weight: bold;
}

.post-item {
  margin-bottom: 10px;
  cursor: pointer;
  transition: transform 0.2s;
}

.post-item:hover {
  transform: translateY(-2px);
}

.post-title {
  margin: 0 0 8px 0;
  font-size: 16px;
  color: #333;
}

.post-preview {
  color: #666;
  font-size: 14px;
  margin: 0 0 12px 0;
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.post-footer {
  display: flex;
  align-items: center;
  font-size: 12px;
  color: #999;
}

.post-footer .author {
  display: flex;
  align-items: center;
  gap: 5px;
  color: #666;
}

.small-avatar {
  background: #c0c4cc;
}

.dot {
  margin: 0 8px;
}

.stats {
  margin-left: auto;
  display: flex;
  gap: 15px;
}

.stats span {
  display: flex;
  align-items: center;
  gap: 3px;
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}
</style>