<template>
  <div v-loading="loading">
    <div v-if="post">
      <el-card class="post-detail">
        <h1>{{ post.title }}</h1>
        <div class="meta">
          <div class="author-info">
            <el-avatar :size="32" :src="authorAvatarUrl" />
            <span>作者: {{ post.author?.username }}</span>
          </div>
          <span>发布于: {{ formatDate(post.created_at) }}</span>
          <el-tag size="small">{{ post.topic?.name }}</el-tag>
        </div>
        <el-divider />
        <div class="content">{{ post.content }}</div>
        <div class="actions">
          <VoteButton :targetId="post.id" targetType="post" :initUpVotes="post.up_votes" />
          <el-button v-if="isOwner" type="danger" size="small" @click="deletePost">删除帖子</el-button>
        </div>
      </el-card>

      <div class="replies-section">
        <h3>回复 ({{ post.replies?.length || 0 }})</h3>
        
        <div class="reply-editor" v-if="userStore.isLoggedIn">
          <el-input v-model="newReply" type="textarea" :rows="3" placeholder="发表你的看法..." />
          <el-button type="primary" style="margin-top: 10px" @click="submitReply">发表回复</el-button>
        </div>
        <div v-else class="login-tip">
          <router-link to="/login">登录</router-link> 后参与讨论
        </div>

        <div class="reply-list">
          <ReplyItem 
            v-for="reply in replies" 
            :key="reply.id" 
            :reply="reply" 
            :postId="post.id"
            @refresh="loadData"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import api from '@/api'
import dayjs from 'dayjs'
import VoteButton from '@/components/VoteButton.vue'
import ReplyItem from '@/components/ReplyItem.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getAvatarUrl } from '@/utils/image'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const post = ref(null)
const replies = ref([])
const loading = ref(true)
const newReply = ref('')

const isOwner = computed(() => post.value?.owner_id === userStore.userInfo?.id)

// 计算属性：获取帖子作者头像的完整 URL
const authorAvatarUrl = computed(() => getAvatarUrl(post.value?.author?.avatar))

const loadData = async () => {
  try {
    const [postRes, replyRes] = await Promise.all([
      api.getPostDetail(route.params.id),
      api.getReplies(route.params.id)
    ])
    post.value = postRes.data
    // 通过 total 字段检查 reply 是否为空，增加一层保险
    if (replyRes.data.total === 0) {
      replies.value = []
    } else {
      replies.value = replyRes.data.replies || []
    }
    
    // 调试信息：输出 API 返回的原始回复数据
    console.log('PostDetail - API 返回的 replyRes:', replyRes)
    console.log('PostDetail - replies.value:', replies.value)
    if (replies.value && replies.value.length > 0) {
      console.log('PostDetail - 第一个回复:', replies.value[0])
      console.log('PostDetail - 第一个回复的 author:', replies.value[0].author)
    }

    console.log('PostDetail - API 的回的PostRes:',postRes)

  } catch (e) {
    if(e.message.includes('404')) router.push('/')
  } finally {
    loading.value = false
  }
}

const submitReply = async () => {
  if (!newReply.value.trim()) return
  try {
    await api.createReply({ content: newReply.value, post_id: post.value.id })
    ElMessage.success('回复成功')
    newReply.value = ''
    loadData()
  } catch (e) {}
}

const deletePost = () => {
  ElMessageBox.confirm('确定删除此帖子？', '警告', { type: 'warning' })
    .then(async () => {
      await api.deletePost(post.value.id)
      ElMessage.success('删除成功')
      router.push('/')
    })
}

const formatDate = (d) => dayjs(d).format('YYYY-MM-DD HH:mm')

onMounted(loadData)
</script>

<style scoped>
.post-detail { margin-bottom: 20px; }
.meta { color: #999; font-size: 13px; display: flex; gap: 15px; align-items: center; margin-bottom: 15px; }
.author-info { display: flex; align-items: center; gap: 8px; }
.content { font-size: 16px; line-height: 1.6; min-height: 100px; }
.actions { margin-top: 20px; display: flex; justify-content: space-between; }
.replies-section { background: #fff; padding: 20px; border-radius: 4px; }
.reply-editor { margin-bottom: 20px; }
.login-tip { padding: 20px; text-align: center; background: #f9f9f9; color: #666; }
</style>