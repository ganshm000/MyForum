<template>
  <div class="topics-page">
    <div class="header">
      <h2>所有话题</h2>
      <el-button v-if="userStore.isLoggedIn" type="primary" @click="$router.push('/topics/create')">创建话题</el-button>
    </div>
    <el-row :gutter="20">
      <el-col :span="8" v-for="topic in topics" :key="topic.id">
        <el-card class="topic-card" shadow="hover" @click="$router.push(`/topics/${topic.id}`)">
          <h3>{{ topic.name }}</h3>
          <p>{{ topic.description || '暂无描述' }}</p>
          <div class="stats">
            <small>帖子: {{ topic.posts?.length || 0 }}</small>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'
import { useUserStore } from '@/stores/user'

const topics = ref([])
const userStore = useUserStore()

onMounted(async () => {
  const res = await api.getTopics()
  topics.value = res.data
})
</script>

<style scoped>
.header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
.topic-card { margin-bottom: 20px; cursor: pointer; height: 150px; }
.topic-card h3 { margin-top: 0; }
.topic-card p { color: #666; font-size: 14px; height: 40px; overflow: hidden; }
.stats { color: #999; font-size: 12px; margin-top: 10px; }
</style>