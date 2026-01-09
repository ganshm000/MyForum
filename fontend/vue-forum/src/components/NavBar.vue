<template>
  <el-menu mode="horizontal" router :default-active="$route.path" class="nav-menu">
    <el-menu-item index="/">
      <el-icon><HomeFilled /></el-icon> 社区论坛
    </el-menu-item>
    <div class="flex-grow" />
    <el-menu-item index="/">首页</el-menu-item>
    <el-menu-item index="/topics">话题</el-menu-item>

    <template v-if="userStore.isLoggedIn">
      <el-menu-item index="/posts/create">
        <el-button type="primary" size="small" circle><el-icon><Plus /></el-icon></el-button>
      </el-menu-item>
      <el-sub-menu index="profile">
        <template #title>
          <el-avatar :size="30" :src="userAvatarUrl" />
          <span style="margin-left: 8px">{{ userStore.userInfo?.username }}</span>
        </template>
        <el-menu-item index="/profile">个人中心</el-menu-item>
        <el-menu-item @click="handleLogout">退出登录</el-menu-item>
      </el-sub-menu>
    </template>

    <template v-else>
      <el-menu-item index="/login">登录</el-menu-item>
      <el-menu-item index="/register">注册</el-menu-item>
    </template>
  </el-menu>
</template>

<script setup>
import { useUserStore } from '@/stores/user'
import { useRouter } from 'vue-router'
import { getAvatarUrl } from '@/utils/image'
import { computed } from 'vue'

const userStore = useUserStore()
const router = useRouter()

// 计算属性：获取用户头像的完整 URL
const userAvatarUrl = computed(() => getAvatarUrl(userStore.userInfo?.avatar))

console.log('this is userAvatarUrl',getAvatarUrl(userStore.userInfo?.avatar))
console.log('this is userInfo',userStore.userInfo)
const handleLogout = () => {
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.nav-menu { padding: 0 20px; }
.flex-grow { flex-grow: 1; }
</style>