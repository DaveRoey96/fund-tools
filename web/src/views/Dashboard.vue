<template>
  <div class="dashboard-container">
    <el-container>
      <!-- 侧边栏 -->
      <el-aside width="220px">
        <div class="logo">
          <el-icon :size="22"><TrendCharts /></el-icon>
          <span>基金工具</span>
        </div>
        
        <el-menu
          :default-active="activeMenu"
          class="side-menu"
          background-color="#FFFFFF"
          text-color="#4B5563"
          active-text-color="#2563EB"
          :router="true"
        >
          <el-menu-item index="/portfolios">
            <el-icon><Wallet /></el-icon>
            <span>投资组合</span>
          </el-menu-item>
          
          <el-menu-item index="/funds">
            <el-icon><Money /></el-icon>
            <span>基金数据</span>
          </el-menu-item>
          
          <el-menu-item index="/reports">
            <el-icon><Document /></el-icon>
            <span>报告中心</span>
          </el-menu-item>
          
          <el-menu-item index="/settings">
            <el-icon><Setting /></el-icon>
            <span>设置</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      
      <!-- 主内容区 -->
      <el-container>
        <el-header>
          <div class="header-left">
            <el-breadcrumb separator="/">
              <el-breadcrumb-item>首页</el-breadcrumb-item>
              <el-breadcrumb-item>{{ currentPage }}</el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <el-input
              v-model="searchQuery"
              placeholder="搜索基金、组合..."
              prefix-icon="Search"
              class="header-search"
              clearable
            />
          </div>
        </el-header>
        
        <el-main>
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script>
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'

export default {
  name: 'Dashboard',
  setup() {
    const route = useRoute()
    const searchQuery = ref('')
    
    const activeMenu = computed(() => route.path)
    
    const currentPage = computed(() => {
      const path = route.path
      if (path.startsWith('/backtest/')) return '回测分析'
      if (path.startsWith('/funds/') && path !== '/funds') return '基金详情'
      const pageMap = {
        '/portfolios': '投资组合',
        '/portfolios/create': '创建组合',
        '/funds': '基金数据',
        '/reports': '报告中心',
        '/settings': '设置'
      }
      return pageMap[path] || '首页'
    })
    
    return {
      searchQuery,
      activeMenu,
      currentPage
    }
  }
}
</script>

<style>
@import url('https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@300;400;500;600;700&display=swap');

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.dashboard-container {
  height: 100vh;
  font-family: 'IBM Plex Sans', -apple-system, BlinkMacSystemFont, sans-serif;
  background-color: #F9FAFB;
}

.el-container {
  height: 100%;
}

/* 侧边栏 */
.el-aside {
  background-color: #FFFFFF !important;
  border-right: 1px solid #E5E7EB;
}

.logo {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 24px;
  color: #111827;
  font-size: 17px;
  font-weight: 600;
  border-bottom: 1px solid #E5E7EB;
}

.logo .el-icon {
  color: #2563EB;
}

.side-menu {
  border-right: none !important;
  padding-top: 12px;
}

.side-menu .el-menu-item {
  height: 42px;
  line-height: 42px;
  margin: 2px 12px;
  border-radius: 6px;
}

.side-menu .el-menu-item:hover {
  background-color: #F3F4F6 !important;
}

.side-menu .el-menu-item.is-active {
  background-color: #EFF6FF !important;
  color: #2563EB !important;
}

/* 顶部导航 */
.el-header {
  background-color: #FFFFFF !important;
  border-bottom: 1px solid #E5E7EB;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}

.header-left .el-breadcrumb__item {
  font-size: 14px;
}

.header-left .el-breadcrumb__inner {
  color: #6B7280 !important;
}

.header-left .el-breadcrumb__inner.is-link:hover {
  color: #111827 !important;
}

.header-left .el-breadcrumb__separator {
  color: #9CA3AF;
}

.header-right {
  display: flex;
  align-items: center;
}

.header-search {
  width: 260px;
}

.header-search .el-input__wrapper {
  background-color: #F3F4F6;
  border: 1px solid transparent;
  border-radius: 6px;
  box-shadow: none;
}

.header-search .el-input__wrapper:hover {
  background-color: #F9FAFB;
  border-color: #E5E7EB;
}

.header-search .el-input__wrapper.is-focus {
  background-color: #FFFFFF;
  border-color: #2563EB;
}

.header-search .el-input__inner {
  color: #374151;
  font-size: 14px;
}

.header-search .el-input__inner::placeholder {
  color: #9CA3AF;
}

/* 主内容区 */
.el-main {
  background-color: #F9FAFB;
  padding: 24px;
  overflow-y: auto;
}

/* 滚动条 */
::-webkit-scrollbar {
  width: 6px;
  height: 6px;
}

::-webkit-scrollbar-track {
  background: transparent;
}

::-webkit-scrollbar-thumb {
  background: #D1D5DB;
  border-radius: 3px;
}

::-webkit-scrollbar-thumb:hover {
  background: #9CA3AF;
}
</style>
