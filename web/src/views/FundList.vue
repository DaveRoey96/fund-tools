<template>
  <div class="fund-list">
    <div class="search-bar">
      <el-input
        v-model="searchKeyword"
        placeholder="输入基金代码或名称搜索..."
        prefix-icon="Search"
        size="large"
        clearable
        @input="debouncedSearch"
        @keyup.enter="searchFunds"
      >
        <template #append>
          <el-button :icon="Search" @click="searchFunds">搜索</el-button>
        </template>
      </el-input>
    </div>

    <div class="tabs">
      <el-tabs v-model="activeTab" @tab-change="handleTabChange">
        <el-tab-pane label="搜索结果" name="search" v-if="searchResults.length > 0">
          <el-table :data="searchResults" style="width: 100%" @row-click="viewFundDetail">
            <el-table-column prop="code" label="基金代码" width="120"></el-table-column>
            <el-table-column prop="name" label="基金名称"></el-table-column>
            <el-table-column prop="type" label="基金类型" width="150"></el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="scope">
                <el-button size="small" type="primary" @click.stop="viewFundDetail(scope.row)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="热门基金" name="popular">
          <el-table :data="popularFunds" style="width: 100%" @row-click="viewFundDetail" v-loading="loading">
            <el-table-column prop="code" label="基金代码" width="120"></el-table-column>
            <el-table-column prop="name" label="基金名称"></el-table-column>
            <el-table-column prop="type" label="基金类型" width="150"></el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="scope">
                <el-button size="small" type="primary" @click.stop="viewFundDetail(scope.row)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { Search } from '@element-plus/icons-vue'

export default {
  name: 'FundList',
  setup() {
    const router = useRouter()
    const searchKeyword = ref('')
    const searchResults = ref([])
    const popularFunds = ref([])
    const activeTab = ref('popular')
    const loading = ref(false)
    let searchTimer = null

    const loadPopularFunds = async () => {
      loading.value = true
      try {
        const response = await axios.get('/api/v1/funds/popular')
        popularFunds.value = response.data
      } catch (error) {
        console.error('加载热门基金失败:', error)
      } finally {
        loading.value = false
      }
    }

    const searchFunds = async () => {
      if (!searchKeyword.value.trim()) {
        searchResults.value = []
        activeTab.value = 'popular'
        return
      }
      loading.value = true
      try {
        const response = await axios.get('/api/v1/funds/search', {
          params: { keyword: searchKeyword.value }
        })
        searchResults.value = response.data
        if (searchResults.value.length > 0) {
          activeTab.value = 'search'
        }
      } catch (error) {
        console.error('搜索失败:', error)
      } finally {
        loading.value = false
      }
    }

    const debouncedSearch = () => {
      if (searchTimer) clearTimeout(searchTimer)
      searchTimer = setTimeout(() => {
        searchFunds()
      }, 500)
    }

    const handleTabChange = (tab) => {
      if (tab === 'popular') {
        loadPopularFunds()
      }
    }

    const viewFundDetail = (row) => {
      router.push(`/funds/${row.code}`)
    }

    onMounted(() => {
      loadPopularFunds()
    })

    return {
      searchKeyword,
      searchResults,
      popularFunds,
      activeTab,
      loading,
      Search,
      searchFunds,
      debouncedSearch,
      handleTabChange,
      viewFundDetail
    }
  }
}
</script>

<style scoped>
.fund-list {
  background: white;
  border-radius: 8px;
  padding: 20px;
}

.search-bar {
  margin-bottom: 20px;
}

.search-bar .el-input {
  max-width: 500px;
}

.tabs {
  margin-top: 20px;
}

:deep(.el-table) {
  cursor: pointer;
}

:deep(.el-table tr:hover) {
  background-color: #f5f7fa;
}
</style>
