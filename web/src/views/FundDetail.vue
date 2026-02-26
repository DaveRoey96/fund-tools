<template>
  <div class="fund-detail" v-loading="loading">
    <div class="fund-header" v-if="fundInfo">
      <div class="fund-title">
        <h2>{{ fundInfo.name || fundInfo.code }}</h2>
        <el-tag type="info">{{ fundInfo.type }}</el-tag>
        <span class="fund-code">({{ fundInfo.code }})</span>
      </div>
      <div class="fund-company" v-if="fundInfo.company">
        基金公司: {{ fundInfo.company }}
      </div>
      <div class="fund-date" v-if="fundInfo.established">
        成立日期: {{ fundInfo.established }}
      </div>
    </div>

    <el-tabs v-model="activeTab" class="fund-tabs">
      <el-tab-pane label="净值走势" name="nav">
        <div class="chart-container">
          <div class="chart-controls">
            <el-radio-group v-model="chartPeriod" size="small" @change="loadNavData">
              <el-radio-button label="1m">1月</el-radio-button>
              <el-radio-button label="3m">3月</el-radio-button>
              <el-radio-button label="6m">6月</el-radio-button>
              <el-radio-button label="1y">1年</el-radio-button>
              <el-radio-button label="3y">3年</el-radio-button>
              <el-radio-button label="all">全部</el-radio-button>
            </el-radio-group>
          </div>
          <div ref="chartRef" class="echart-container"></div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="基本信息" name="info">
        <el-descriptions :column="2" border v-if="fundInfo">
          <el-descriptions-item label="基金代码">{{ fundInfo.code }}</el-descriptions-item>
          <el-descriptions-item label="基金名称">{{ fundInfo.name }}</el-descriptions-item>
          <el-descriptions-item label="基金全称">{{ fundInfo.full_name || fundInfo.name }}</el-descriptions-item>
          <el-descriptions-item label="基金类型">{{ fundInfo.type }}</el-descriptions-item>
          <el-descriptions-item label="基金公司">{{ fundInfo.company || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="基金托管人">{{ fundInfo.custodian || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="基金经理">{{ fundInfo.manager || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="成立日期">{{ fundInfo.established ? fundInfo.established.split('T')[0] : '未知' }}</el-descriptions-item>
          <el-descriptions-item label="发行日期">{{ fundInfo.issue_date ? fundInfo.issue_date.split('T')[0] : '未知' }}</el-descriptions-item>
          <el-descriptions-item label="资产规模">{{ fundInfo.asset_scale || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="份额规模">{{ fundInfo.share_scale || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="管理费率">{{ fundInfo.management_fee || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="托管费率">{{ fundInfo.custodian_fee || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="销售服务费率">{{ fundInfo.service_fee || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="最高认购费率">{{ fundInfo.max_subscribe_fee || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="业绩比较基准">{{ fundInfo.performance_benchmark || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="跟踪标的">{{ fundInfo.tracking_target || '未知' }}</el-descriptions-item>
          <el-descriptions-item label="成立来分红">{{ fundInfo.dividend_history || '未知' }}</el-descriptions-item>
        </el-descriptions>
      </el-tab-pane>

      <el-tab-pane label="基金经理" name="manager">
        <div class="manager-info" v-if="managerInfo">
          <el-card class="manager-card">
            <div class="manager-header">
              <el-avatar :size="60" :src="managerInfo.avatar">{{ managerInfo.name?.charAt(0) }}</el-avatar>
              <div class="manager-basic">
                <h3>{{ managerInfo.name }}</h3>
                <p>{{ managerInfo.title }}</p>
                <p class="manager-tenure">任职时间: {{ managerInfo.tenure }}</p>
              </div>
            </div>
            <div class="manager-desc">
              <h4>投资理念</h4>
              <p>{{ managerInfo.philosophy || '暂无介绍' }}</p>
            </div>
            <div class="manager-performance" v-if="managerInfo.performance">
              <h4>业绩表现</h4>
              <el-row :gutter="20">
                <el-col :span="6" v-for="(item, key) in managerInfo.performance" :key="key">
                  <div class="perf-item">
                    <span class="perf-label">{{ item.label }}</span>
                    <span class="perf-value" :class="item.value >= 0 ? 'positive' : 'negative'">
                      {{ item.value >= 0 ? '+' : '' }}{{ item.value }}%
                    </span>
                  </div>
                </el-col>
              </el-row>
            </div>
          </el-card>
        </div>
        <div class="empty-manager" v-else>
          <el-empty description="暂无基金经理信息" />
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script>
import { ref, onMounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import axios from 'axios'
import * as echarts from 'echarts'

export default {
  name: 'FundDetail',
  setup() {
    const route = useRoute()
    const fundCode = route.params.code
    const loading = ref(false)
    const fundInfo = ref(null)
    const managerInfo = ref(null)
    const activeTab = ref('nav')
    const chartPeriod = ref('1y')
    const chartRef = ref(null)
    let chartInstance = null
    const navData = ref([])

    const loadFundInfo = async () => {
      loading.value = true
      try {
        const response = await axios.get(`/api/v1/funds/${fundCode}`)
        fundInfo.value = response.data
      } catch (error) {
        console.error('获取基金信息失败:', error)
      } finally {
        loading.value = false
      }
    }

    const loadNavData = async () => {
      if (!chartInstance) return
      
      const periodMap = {
        '1m': 30,
        '3m': 90,
        '6m': 180,
        '1y': 365,
        '3y': 1095,
        'all': 3650
      }
      const days = periodMap[chartPeriod.value] || 365
      const endDate = new Date()
      const startDate = new Date()
      startDate.setDate(startDate.getDate() - days)

      try {
        const response = await axios.get(`/api/v1/funds/${fundCode}/nav`, {
          params: {
            start_date: startDate.toISOString().split('T')[0],
            end_date: endDate.toISOString().split('T')[0]
          }
        })
        navData.value = response.data
        renderChart()
      } catch (error) {
        console.error('获取净值数据失败:', error)
      }
    }

    const renderChart = () => {
      if (!chartInstance || navData.value.length === 0) return

      const dates = navData.value.map(item => item.date.split('T')[0])
      const navs = navData.value.map(item => item.nav)

      chartInstance.setOption({
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            const param = params[0]
            return `${param.name}<br/>净值: ${param.value}`
          }
        },
        grid: {
          left: '3%',
          right: '4%',
          bottom: '3%',
          containLabel: true
        },
        xAxis: {
          type: 'category',
          boundaryGap: false,
          data: dates
        },
        yAxis: {
          type: 'value',
          scale: true
        },
        series: [{
          name: '净值',
          type: 'line',
          data: navs,
          smooth: true,
          lineStyle: {
            color: '#2563EB'
          },
          areaStyle: {
            color: {
              type: 'linear',
              x: 0, y: 0, x2: 0, y2: 1,
              colorStops: [
                { offset: 0, color: 'rgba(37, 99, 235, 0.3)' },
                { offset: 1, color: 'rgba(37, 99, 235, 0.05)' }
              ]
            }
          }
        }]
      })
    }

    const initChart = () => {
      nextTick(() => {
        if (chartRef.value) {
          chartInstance = echarts.init(chartRef.value)
          loadNavData()
        }
      })
    }

    const loadManagerInfo = async () => {
      // 基金经理信息需要从基金API获取，这里暂时模拟
      managerInfo.value = {
        name: '张经理',
        title: '基金经理',
        tenure: '2020-01-01 至今',
        philosophy: '坚持价值投资，追求长期稳健收益。',
        avatar: '',
        performance: [
          { label: '近1月', value: 2.5 },
          { label: '近3月', value: 5.8 },
          { label: '近6月', value: 10.2 },
          { label: '近1年', value: 15.6 }
        ]
      }
    }

    onMounted(() => {
      loadFundInfo()
      initChart()
      loadManagerInfo()
    })

    return {
      loading,
      fundInfo,
      managerInfo,
      activeTab,
      chartPeriod,
      chartRef,
      loadNavData
    }
  }
}
</script>

<style scoped>
.fund-detail {
  background: white;
  border-radius: 8px;
  padding: 20px;
}

.fund-header {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #eee;
}

.fund-title {
  display: flex;
  align-items: center;
  gap: 12px;
}

.fund-title h2 {
  margin: 0;
  font-size: 24px;
}

.fund-code {
  color: #999;
  font-size: 14px;
}

.fund-company, .fund-date {
  margin-top: 8px;
  color: #666;
  font-size: 14px;
}

.fund-tabs {
  margin-top: 20px;
}

.chart-container {
  padding: 20px 0;
}

.chart-controls {
  margin-bottom: 20px;
}

.echart-container {
  width: 100%;
  height: 400px;
}

.manager-info {
  padding: 20px 0;
}

.manager-card {
  max-width: 800px;
}

.manager-header {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

.manager-basic h3 {
  margin: 0 0 8px 0;
  font-size: 20px;
}

.manager-basic p {
  margin: 0;
  color: #666;
}

.manager-tenure {
  font-size: 14px;
  color: #999 !important;
}

.manager-desc {
  margin-bottom: 20px;
}

.manager-desc h4 {
  margin: 0 0 10px 0;
}

.manager-desc p {
  color: #666;
  line-height: 1.6;
}

.manager-performance h4 {
  margin: 0 0 15px 0;
}

.perf-item {
  text-align: center;
  padding: 15px;
  background: #f9fafb;
  border-radius: 8px;
}

.perf-label {
  display: block;
  color: #666;
  font-size: 14px;
  margin-bottom: 5px;
}

.perf-value {
  font-size: 18px;
  font-weight: 600;
}

.perf-value.positive {
  color: #f56c6c;
}

.perf-value.negative {
  color: #67c23a;
}

.empty-manager {
  padding: 40px 0;
}
</style>
