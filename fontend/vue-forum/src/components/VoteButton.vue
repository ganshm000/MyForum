<template>
  <div class="vote-container">
    <el-button 
      size="small" 
      :type="currentVote === 'up' ? 'primary' : ''" 
      @click="handleVote('up')"
      plain
    >
      <el-icon><CaretTop /></el-icon> {{ upVotes }}
    </el-button>
    <el-button 
      size="small" 
      :type="currentVote === 'down' ? 'danger' : ''" 
      @click="handleVote('down')"
      plain
    >
      <el-icon><CaretBottom /></el-icon>
    </el-button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import api from '@/api'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const props = defineProps({
  targetId: Number,
  targetType: String, // 'post' | 'reply' | 'user'
  initUpVotes: Number,
  initDownVotes: Number
})

const upVotes = ref(props.initUpVotes)
const currentVote = ref('') // 'up', 'down', or ''
const userStore = useUserStore()

// 初始化加载用户投票状态
const initStatus = async () => {
  if (userStore.isLoggedIn) {
    try {
      const res = await api.getVoteStats(props.targetId, props.targetType)
      currentVote.value = res.data.user_vote || ''
      
      upVotes.value = res.data.up_votes
      console.log('this is VoteButton original data',res)
    } catch (e) { console.error(e) }
  }
}

watch(() => props.targetId, initStatus, { immediate: true })

const handleVote = async (type) => {
  if (!userStore.isLoggedIn) return ElMessage.warning('请先登录')
  
  try {
    if (currentVote.value === type) {
      // 取消投票
      console.log('尝试取消投票')
      await api.cancelVote(props.targetId, props.targetType)
      currentVote.value = ''
      if (type === 'up') upVotes.value--
    } else {
      // 投票（如果之前投了相反的，后端逻辑应该处理，前端简单处理UI）
      console.log('尝试投票')
      console.log(props.targetId,props.targetType,type)
      await api.vote({ target_id: props.targetId, target_type: props.targetType, vote_type: type })

      if (currentVote.value === 'up') upVotes.value-- // 如果之前是赞，现在改踩，赞数减一
      currentVote.value = type
      if (type === 'up') upVotes.value++
    }
  } catch (error) {
    // 错误处理交由拦截器
  }
}
</script>

<style scoped>
.vote-container { display: inline-flex; gap: 5px; }
</style>