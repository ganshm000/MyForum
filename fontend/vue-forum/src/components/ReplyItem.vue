<template>
  <div class="reply-item">
    <div class="reply-header">
      <div class="author-info">
        <el-avatar :size="24" :src="authorAvatarUrl" />
        <span class="author">{{ reply.author?.username || '未知用户' }}</span>
      </div>
      <span class="time">{{ formatDate(reply.created_at) }}</span>
      <div class="actions">
        <VoteButton :targetId="reply.id" targetType="reply" :initUpVotes="reply.up_votes" />
        <el-button link type="primary" size="small" @click="showReplyBox = !showReplyBox">回复</el-button>
        <el-button v-if="isOwner" link type="danger" size="small" @click="handleDelete">删除</el-button>
      </div>
    </div>
    <div class="reply-content">{{ reply.content }}</div>
    
    <!-- 回复输入框 -->
    <div v-if="showReplyBox" class="reply-input">
      <el-input v-model="replyContent" placeholder="写下你的回复..." size="small">
        <template #append>
          <el-button @click="submitReply">发送</el-button>
        </template>
      </el-input>
    </div>

    <!-- 递归子回复 -->
    <div v-if="reply.replies && reply.replies.length" class="nested-replies">
      <ReplyItem 
        v-for="sub in reply.replies" 
        :key="sub.id" 
        :reply="sub" 
        :postId="postId"
        @refresh="$emit('refresh')"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watchEffect } from 'vue'
import { useUserStore } from '@/stores/user'
import api from '@/api'
import { ElMessage, ElMessageBox } from 'element-plus'
import dayjs from 'dayjs'
import VoteButton from './VoteButton.vue'
import { getAvatarUrl } from '@/utils/image'

const props = defineProps(['reply', 'postId'])
const emit = defineEmits(['refresh'])
const userStore = useUserStore()

// 调试信息：输出 reply 和 reply.author
watchEffect(() => {
  console.log('ReplyItem - reply:', props.reply)
  console.log('ReplyItem - reply.author:', props.reply?.author)
})

const showReplyBox = ref(false)
const replyContent = ref('')

const isOwner = computed(() => userStore.userInfo?.id === props.reply.author_id)
const formatDate = (date) => dayjs(date).format('YYYY-MM-DD HH:mm')

// 计算属性：获取回复作者头像的完整 URL
const authorAvatarUrl = computed(() => getAvatarUrl(props.reply?.author?.avatar))

const submitReply = async () => {
  if (!replyContent.value.trim()) return
  try {
    await api.createNestedReply(props.reply.id, {
      content: replyContent.value,
      post_id: props.postId
    })
    ElMessage.success('回复成功')
    replyContent.value = ''
    showReplyBox.value = false
    emit('refresh')
  } catch (e) {}
}

const handleDelete = () => {
  ElMessageBox.confirm('确定删除此回复吗？', '提示', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(async () => {
      await api.deleteReply(props.reply.id)
      ElMessage.success('删除成功')
      emit('refresh')
    })
}
</script>

<style scoped>
.reply-item { border-left: 2px solid #e4e7ed; padding-left: 15px; margin-top: 10px; }
.reply-header { display: flex; align-items: center; gap: 10px; font-size: 12px; color: #666; margin-bottom: 5px; }
.author-info { display: flex; align-items: center; gap: 6px; }
.author { font-weight: bold; color: #333; }
.actions { margin-left: auto; display: flex; align-items: center; gap: 10px; }
.reply-content { font-size: 14px; margin-bottom: 5px; }
.nested-replies { margin-left: 10px; }
.reply-input { margin: 10px 0; }
</style>