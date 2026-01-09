<template>
  <div class="home">
    <div class="filter-bar">
      <h2>最新帖子</h2>
      <el-radio-group v-model="sortBy" @change="loadPosts">
        <el-radio-button label="time">最新</el-radio-button>
        <el-radio-button label="hot">最热</el-radio-button>
      </el-radio-group>
    </div>

    <div v-loading="loading">
      <el-empty v-if="!posts.length" description="暂无帖子" />
      <el-card v-for="post in posts" :key="post.id" class="post-card" shadow="hover" @click="$router.push(`/posts/${post.id}`)">
        <template #header>
          <div class="card-header">
            <span class="post-title">{{ post.title }}</span>
            <el-tag size="small" type="info">{{ post.topic?.name }}</el-tag>
          </div>
        </template>
        <div class="post-summary">{{ post.content.substring(0, 100) }}...</div>
        <div class="post-footer">
          <div class="author-info">
            <el-avatar :size="24" :src="getPostAuthorAvatar(post)" />
            <span>{{ post.author?.username }}</span>
          </div>
          <span><el-icon><ChatDotRound /></el-icon> {{ post.reply_count }}</span>
          <span><el-icon><Star /></el-icon> {{ post.up_votes }}</span>
          <span class="hot-value"><el-icon><Trophy/></el-icon> {{ calculateHot(post) }}</span>
          <span class="time">{{ formatDate(post.created_at) }}</span>
        </div>
      </el-card>
    </div>

    <el-pagination
      background
      layout="prev, pager, next"
      :total="total"
      v-model:current-page="page"
      :page-size="pageSize"
      @current-change="loadPosts"
      class="pagination"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { Trophy } from '@element-plus/icons-vue';
import api from '@/api'
import dayjs from 'dayjs'
import { getAvatarUrl } from '@/utils/image'

const posts = ref([])
const loading = ref(false)
const page = ref(1)
const pageSize = ref(10)
const total = ref(0)
const sortBy = ref('time')

// 计算属性：获取帖子作者头像的完整 URL
const getPostAuthorAvatar = (post) => getAvatarUrl(post?.author?.avatar)

const loadPosts = async () => {
  loading.value = true
  try {
    const res = await api.getPosts({
      page: page.value,
      page_size: pageSize.value,
      sort_by: sortBy.value
    })
    console.log('this is original data from getPostsAPI',res)
    posts.value = res.data.posts
    total.value = res.data.total
  } finally {
    loading.value = false
  }
}

const formatDate = (date) => dayjs(date).format('YYYY-MM-DD')

// 计算热度：up_votes + down_votes + reply_count
const calculateHot = (post) => {
  return (post.up_votes || 0) + (post.down_votes || 0) + (post.reply_count || 0)
}

onMounted(loadPosts)
</script>

<style scoped>
.filter-bar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.post-card { margin-bottom: 15px; cursor: pointer; transition: all 0.3s; }
.post-card:hover { transform: translateY(-2px); }
.card-header { display: flex; justify-content: space-between; align-items: center; }
.post-title { font-weight: bold; font-size: 16px; }
.post-summary { color: #666; font-size: 14px; margin: 10px 0; }
.post-footer { display: flex; gap: 20px; color: #999; font-size: 12px; align-items: center; }
.post-footer span { display: flex; align-items: center; gap: 4px; }
.author-info { display: flex; align-items: center; gap: 6px; }
.author-info .el-avatar { flex-shrink: 0; }
.hot-value { color: #ff6b6b; font-weight: bold; }
.hot-value .el-icon { color: #ff6b6b; }
.pagination { margin-top: 20px; display: flex; justify-content: center; }
</style>