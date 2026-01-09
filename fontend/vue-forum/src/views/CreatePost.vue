<template>
  <el-card header="发布新帖子">
    <el-form :model="form" label-width="80px">
      <el-form-item label="标题">
        <el-input v-model="form.title" placeholder="请输入标题" />
      </el-form-item>
      <el-form-item label="话题">
        <el-select v-model="form.topic_id" placeholder="选择话题">
          <el-option v-for="t in topics" :key="t.id" :label="t.name" :value="t.id" />
        </el-select>
        <el-button link @click="$router.push('/topics/create')" style="margin-left: 10px">新建话题</el-button>
      </el-form-item>
      <el-form-item label="内容">
        <el-input v-model="form.content" type="textarea" :rows="10" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit">发布</el-button>
      </el-form-item>
    </el-form>
  </el-card>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'

const router = useRouter()
const topics = ref([])
const form = ref({ title: '', content: '', topic_id: null })

onMounted(async () => {
  const res = await api.getTopics()
  topics.value = res.data
})

const submit = async () => {
  if (!form.value.title || !form.value.content || !form.value.topic_id) {
    return ElMessage.warning('请填写完整')
  }
  try {
    await api.createPost(form.value)
    ElMessage.success('发布成功')
    router.push('/')
  } catch (e) {}
}
</script>