<template>
  <div class="create-topic-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>创建新话题</span>
        </div>
      </template>
      
      <el-form 
        ref="formRef" 
        :model="form" 
        :rules="rules" 
        label-width="80px"
        label-position="top"
      >
        <el-form-item label="话题名称" prop="name">
          <el-input 
            v-model="form.name" 
            placeholder="例如：前端技术、Go语言学习 (最多100字)" 
            maxlength="100"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="话题描述" prop="description">
          <el-input 
            v-model="form.description" 
            type="textarea" 
            :rows="4" 
            placeholder="简要描述这个话题的主旨 (最多500字)"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="submit" :loading="loading">立即创建</el-button>
          <el-button @click="$router.back()">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/api'
import { ElMessage } from 'element-plus'

const router = useRouter()
const formRef = ref(null)
const loading = ref(false)

const form = reactive({
  name: '',
  description: ''
})

const rules = {
  name: [
    { required: true, message: '请输入话题名称', trigger: 'blur' },
    { min: 1, max: 100, message: '长度在 1 到 100 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 500, message: '描述不能超过 500 个字符', trigger: 'blur' }
  ]
}

const submit = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        const res = await api.createTopic(form)
        ElMessage.success('话题创建成功')
        // 跳转到新创建的话题详情页，或者话题列表页
        router.push(`/topics/${res.data.id}`)
      } catch (error) {
        // Error handled globally
      } finally {
        loading.value = false
      }
    }
  })
}
</script>

<style scoped>
.create-topic-container {
  max-width: 800px;
  margin: 0 auto;
}
</style>