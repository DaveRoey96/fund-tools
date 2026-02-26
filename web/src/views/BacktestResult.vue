<template>
  <div class="backtest-result">
    <div class="header">
      <h2>组合回测分析</h2>
      <div class="actions">
        <el-button @click="loadLastBacktest" type="info">
          <el-icon><Refresh /></el-icon>
          加载历史回测
        </el-button>
        <el-button @click="showBacktestDialog = true" type="primary">
          <el-icon><Calendar /></el-icon>
          重新回测
        </el-button>
      </div>
    </div>
    
    <!-- 回测参数表单 -->
    <el-dialog v-model="showBacktestDialog" title="回测参数设置" width="600px">
      <el-form :model="backtestParams" label-width="120px">
        <el-form-item label="初始资金">
          <el-input-number 
            v-model="backtestParams.initial_cash" 
            :min="1000" 
            :step="1000"
            placeholder="请输入初始资金"
          ></el-input-number>
        </el-form-item>
        <el-form-item label="开始日期">
          <el-date-picker
            v-model="backtestParams.start_date"
            type="date"
            placeholder="选择开始日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item label="结束日期">
          <el-date-picker
            v-model="backtestParams.end_date"
            type="date"
            placeholder="选择结束日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item label="基准指数">
          <el-select v-model="backtestParams.benchmark" placeholder="请选择基准指数">
            <el-option label="沪深300 (000300)" value="000300"></el-option>
            <el-option label="上证指数 (000001)" value="000001"></el-option>
            <el-option label="创业板指 (399006)" value="399006"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showBacktestDialog = false">取消</el-button>
        <el-button type="primary" @click="runBacktest" :loading="isRunning">开始回测</el-button>
      </template>
    </el-dialog>
    
    <!-- 回测结果展示 -->
    <div v-if="backtestResult" class="result-container">
      <!-- 关键指标卡片 -->
      <div class="metrics-cards">
        <el-card class="metric-card">
          <div class="metric-value">{{ formatCurrency(backtestResult.InitialCash) }}</div>
          <div class="metric-label">总投入</div>
        </el-card>
        <el-card class="metric-card">
          <div class="metric-value">{{ formatCurrency(backtestResult.TotalProfit) }}</div>
          <div class="metric-label">累计收益</div>
        </el-card>
        <el-card class="metric-card">
          <div class="metric-value">{{ formatPercent(backtestResult.Volatility) }}</div>
          <div class="metric-label">年化波动率</div>
        </el-card>
        <el-card class="metric-card">
          <div class="metric-value">{{ formatPercent(backtestResult.MaxDrawdown) }}</div>
          <div class="metric-label">最大回撤</div>
        </el-card>
        <el-card class="metric-card">
          <div class="metric-value">{{ backtestResult.SharpeRatio.toFixed(2) }}</div>
          <div class="metric-label">夏普比率</div>
        </el-card>
        <el-card class="metric-card">
          <div class="metric-value">{{ formatPercent(backtestResult.Alpha) }}</div>
          <div class="metric-label">阿尔法</div>
        </el-card>
      </div>
      
      <!-- 图表区域 -->
      <div class="charts-container">
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>收益对比图</span>
              <div class="benchmark-selector">
                <span style="margin-right: 10px;">基准指数:</span>
                <el-select v-model="backtestParams.benchmark" size="small" style="width: 150px;" @change="onBenchmarkChange">
                  <el-option label="沪深300" value="000300"></el-option>
                  <el-option label="上证指数" value="000001"></el-option>
                  <el-option label="创业板指" value="399006"></el-option>
                </el-select>
              </div>
            </div>
          </template>
          <div ref="returnChart" style="width: 100%; height: 400px;"></div>
        </el-card>
        
        <el-card class="chart-card">
          <template #header>
            <div class="card-header">
              <span>基金收益贡献</span>
            </div>
          </template>
          <div ref="contributionChart" style="width: 100%; height: 400px;"></div>
        </el-card>
      </div>
      
      <!-- 基金贡献度详情 -->
      <el-card class="contribution-details">
        <template #header>
          <div class="card-header">
            <span>基金收益贡献详情</span>
          </div>
        </template>
        <el-table :data="backtestResult.FundContributions || []" style="width: 100%">
          <el-table-column prop="FundCode" label="基金代码" width="120"></el-table-column>
          <el-table-column prop="FundName" label="基金名称"></el-table-column>
          <el-table-column prop="Weight" label="配置权重" width="120">
            <template #default="scope">
              {{ formatPercent(scope.row.Weight) }}
            </template>
          </el-table-column>
          <el-table-column prop="Contribution" label="收益贡献" width="120">
            <template #default="scope">
              {{ formatPercent(scope.row.Contribution) }}
            </template>
          </el-table-column>
        </el-table>
        <div v-if="!backtestResult.FundContributions || backtestResult.FundContributions.length === 0" class="no-contribution-data">
          <el-empty description="暂无基金收益贡献数据"></el-empty>
        </div>
      </el-card>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="isLoading" class="loading-container">
      <el-skeleton :rows="5" animated />
    </div>
    
    <!-- 无数据提示 -->
    <div v-if="!backtestResult && !isLoading" class="no-data">
      <el-empty description="暂无回测数据，请点击开始回测">
        <el-button type="primary" @click="showBacktestDialog = true">开始回测</el-button>
      </el-empty>
    </div>
  </div>
</template>

<script>
import axios from 'axios'
import * as echarts from 'echarts'

export default {
  name: 'BacktestResult',
  data() {
    return {
      showBacktestDialog: false,
      isLoading: false,
      isRunning: false,
      backtestResult: null,
      backtestParams: {
        portfolio_id: 0,
        initial_cash: 100000,
        start_date: '',
        end_date: '',
        benchmark: '000300'
      },
      returnChart: null,
      contributionChart: null
    }
  },
  mounted() {
    this.backtestParams.portfolio_id = parseInt(this.$route.params.portfolioId)
    this.loadLastBacktest()
  },
  beforeUnmount() {
    if (this.returnChart) {
      this.returnChart.dispose()
    }
    if (this.contributionChart) {
      this.contributionChart.dispose()
    }
  },
  methods: {
    async loadLastBacktest() {
      try {
        this.isLoading = true
        
        // 获取组合信息，用于计算基金收益贡献
        const portfolioResponse = await axios.get(`/api/v1/portfolios/${this.backtestParams.portfolio_id}`)
        const portfolio = portfolioResponse.data
        
        // 获取历史回测记录
        const response = await axios.get(`/api/v1/backtest/history/${this.backtestParams.portfolio_id}`)
        if (response.data && response.data.length > 0) {
          // 选择最新的回测记录
          const latestBacktest = response.data[0]
          
          // 构建完整的回测结果对象
          const backtestResult = {
            PortfolioID: latestBacktest.portfolio_id,
            StartDate: latestBacktest.start_date,
            EndDate: latestBacktest.end_date,
            InitialCash: latestBacktest.initial_cash,
            FinalValue: latestBacktest.final_value,
            TotalReturn: latestBacktest.total_return,
            TotalProfit: latestBacktest.total_profit || (latestBacktest.final_value - latestBacktest.initial_cash), // 累计收益金额
            AnnualReturn: latestBacktest.annual_return,
            Volatility: latestBacktest.volatility,
            MaxDrawdown: latestBacktest.max_drawdown,
            SharpeRatio: latestBacktest.sharpe_ratio,
            Benchmark: latestBacktest.benchmark,
            BenchmarkReturn: latestBacktest.benchmark_return,
            Alpha: latestBacktest.alpha,
            Beta: latestBacktest.beta,
            DailyReturns: latestBacktest.results ? latestBacktest.results.map(item => ({
              Date: item.date,
              PortfolioValue: item.portfolio_value,
              PortfolioReturn: 0, // 计算日收益率
              BenchmarkValue: item.benchmark_value,
              BenchmarkReturn: 0 // 计算日收益率
            })) : [],
            FundContributions: latestBacktest.fund_contributions ? latestBacktest.fund_contributions.map(item => ({
              FundCode: item.fund_code || item.FundCode,
              FundName: item.fund_name || item.FundName,
              Weight: item.weight || item.Weight,
              Contribution: item.contribution || item.Contribution
            })) : []
          }
          
          // 计算日收益率
          if (backtestResult.DailyReturns.length > 1) {
            for (let i = 1; i < backtestResult.DailyReturns.length; i++) {
              const prev = backtestResult.DailyReturns[i-1]
              const current = backtestResult.DailyReturns[i]
              if (prev.PortfolioValue > 0) {
                current.PortfolioReturn = (current.PortfolioValue - prev.PortfolioValue) / prev.PortfolioValue
              }
              if (prev.BenchmarkValue > 0) {
                current.BenchmarkReturn = (current.BenchmarkValue - prev.BenchmarkValue) / prev.BenchmarkValue
              }
            }
          }
          
          this.backtestResult = backtestResult
          this.$nextTick(() => {
            this.initCharts()
          })
        }
      } catch (error) {
        console.log('无历史回测数据')
      } finally {
        this.isLoading = false
      }
    },
    
    async runBacktest() {
      try {
        this.isRunning = true
        // 直接使用YYYY-MM-DD格式的日期字符串
        const backtestData = {
          ...this.backtestParams
        }
        const response = await axios.post('/api/v1/backtest/run', backtestData)
        
        // 转换后端返回的蛇形命名法数据为驼峰命名法
        const data = response.data
        this.backtestResult = {
          PortfolioID: data.portfolio_id,
          StartDate: data.start_date,
          EndDate: data.end_date,
          InitialCash: data.initial_cash,
          FinalValue: data.final_value,
          TotalReturn: data.total_return,
          TotalProfit: data.total_profit, // 累计收益金额
          AnnualReturn: data.annual_return,
          Volatility: data.volatility,
          MaxDrawdown: data.max_drawdown,
          SharpeRatio: data.sharpe_ratio,
          Benchmark: data.benchmark,
          BenchmarkReturn: data.benchmark_return,
          Alpha: data.alpha,
          Beta: data.beta,
          DailyReturns: data.daily_returns ? data.daily_returns.map(item => ({
            Date: item.date,
            PortfolioValue: item.portfolio_value,
            PortfolioReturn: item.portfolio_return,
            BenchmarkValue: item.benchmark_value,
            BenchmarkReturn: item.benchmark_return
          })) : [],
          FundContributions: data.fund_contributions ? data.fund_contributions.map(item => ({
            FundCode: item.fund_code,
            FundName: item.fund_name,
            Weight: item.weight,
            Contribution: item.contribution
          })) : []
        }
        
        this.showBacktestDialog = false
        this.$message.success('回测完成')
        this.$nextTick(() => {
          this.initCharts()
        })
      } catch (error) {
        this.$message.error('回测失败: ' + error.response?.data?.error || '未知错误')
      } finally {
        this.isRunning = false
      }
    },
    
    initCharts() {
      this.$nextTick(() => {
        this.initReturnChart()
        this.initContributionChart()
      })
    },
    
    initReturnChart() {
      if (!this.backtestResult || !this.backtestResult.DailyReturns) return
      
      const chartDom = this.$refs.returnChart
      if (!chartDom) return
      
      this.returnChart = echarts.init(chartDom)
      
      const dates = this.backtestResult.DailyReturns.map(item => {
        const date = new Date(item.Date)
        return date.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
      })
      const portfolioValues = this.backtestResult.DailyReturns.map(item => item.PortfolioValue)
      const benchmarkValues = this.backtestResult.DailyReturns.map(item => item.BenchmarkValue)
      
      // 找到组合价值的最高点和最低点
      let maxPortfolioValue = -Infinity
      let maxPortfolioIndex = 0
      let minPortfolioValue = Infinity
      let minPortfolioIndex = 0
      
      portfolioValues.forEach((value, index) => {
        if (value > maxPortfolioValue) {
          maxPortfolioValue = value
          maxPortfolioIndex = index
        }
        if (value < minPortfolioValue) {
          minPortfolioValue = value
          minPortfolioIndex = index
        }
      })
      
      const option = {
        title: {
          text: '组合与基准收益对比'
        },
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            let result = params[0].axisValue + '<br/>'
            params.forEach(param => {
              result += param.marker + param.seriesName + ': ¥' + param.value.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) + '<br/>'
            })
            return result
          }
        },
        legend: {
          data: ['组合价值', '基准指数']
        },
        grid: {
          left: '3%',
          right: '4%',
          bottom: '3%',
          containLabel: true
        },
        xAxis: {
          type: 'category',
          data: dates,
          axisLabel: {
            rotate: 45
          }
        },
        yAxis: {
          type: 'value',
          axisLabel: {
            formatter: function(value) {
              return '¥' + (value / 1000).toFixed(0) + 'K'
            }
          }
        },
        series: [
          {
            name: '组合价值',
            type: 'line',
            data: portfolioValues,
            smooth: true,
            itemStyle: { color: '#409EFF' },
            markPoint: {
              data: [
                {
                  type: 'max',
                  name: '最高点',
                  itemStyle: { color: '#67C23A' },
                  label: {
                    formatter: function(params) {
                      return '¥' + params.value.toLocaleString('zh-CN', { minimumFractionDigits: 0, maximumFractionDigits: 0 })
                    }
                  }
                },
                {
                  type: 'min',
                  name: '最低点',
                  itemStyle: { color: '#F56C6C' },
                  label: {
                    formatter: function(params) {
                      return '¥' + params.value.toLocaleString('zh-CN', { minimumFractionDigits: 0, maximumFractionDigits: 0 })
                    }
                  }
                }
              ],
              symbolSize: 60
            }
          },
          {
            name: '基准指数',
            type: 'line',
            data: benchmarkValues,
            smooth: true,
            itemStyle: { color: '#E6A23C' }
          }
        ]
      }
      
      this.returnChart.setOption(option)
    },
    
    initContributionChart() {
      if (!this.backtestResult) return
      
      const chartDom = this.$refs.contributionChart
      if (!chartDom) return
      
      this.contributionChart = echarts.init(chartDom)
      
      let data = []
      if (this.backtestResult.FundContributions && this.backtestResult.FundContributions.length > 0) {
        data = this.backtestResult.FundContributions.map(item => ({
          name: `${item.FundCode}\n${item.FundName}`,
          value: Math.abs(item.Contribution * 100), // 使用绝对值确保所有数据都能显示
          contribution: item.Contribution * 100 // 保存原始贡献值用于tooltip
        }))
      } else {
        // 当没有基金收益贡献数据时，显示提示信息
        data = [{ name: '无数据', value: 100 }]
      }
      
      const option = {
        title: {
          text: '基金收益贡献占比',
          left: 'center'
        },
        tooltip: {
          trigger: 'item',
          formatter: function(params) {
            // 显示原始贡献值（包括正负号）
            const contribution = params.data.contribution || params.value
            return `${params.seriesName} <br/>${params.name}: ${contribution.toFixed(2)}%`
          }
        },
        series: [
          {
            name: '收益贡献',
            type: 'pie',
            radius: ['40%', '70%'],
            avoidLabelOverlap: false,
            itemStyle: {
              borderRadius: 10,
              borderColor: '#fff',
              borderWidth: 2
            },
            label: {
              show: true,
              formatter: function(params) {
                // 显示原始贡献值（包括正负号）
                const contribution = params.data.contribution || params.value
                return `${params.name}: ${contribution.toFixed(2)}%`
              }
            },
            emphasis: {
              label: {
                show: true,
                fontSize: 14,
                fontWeight: 'bold',
                formatter: function(params) {
                  // 显示原始贡献值（包括正负号）
                  const contribution = params.data.contribution || params.value
                  return `${params.name}: ${contribution.toFixed(2)}%`
                }
              }
            },
            data: data
          }
        ]
      }
      
      this.contributionChart.setOption(option)
    },
    
    formatPercent(value) {
      if (value === undefined || value === null) return '0.00%'
      return (value * 100).toFixed(2) + '%'
    },
    
    formatCurrency(value) {
      if (value === undefined || value === null) return '¥0.00'
      return '¥' + value.toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
    },
    
    onBenchmarkChange() {
      // 切换基准指数后，提示用户需要重新回测
      this.$message.info('已切换基准指数，请点击"重新回测"按钮查看新的对比结果')
    }
  }
}
</script>

<style scoped>
.backtest-result {
  background: white;
  padding: 20px;
  border-radius: 4px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.metrics-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.metric-card {
  text-align: center;
}

.metric-value {
  font-size: 24px;
  font-weight: bold;
  color: #409EFF;
  margin-bottom: 5px;
}

.metric-label {
  font-size: 14px;
  color: #666;
}

.charts-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-bottom: 30px;
}

.chart-card {
  height: 450px;
}

.contribution-details {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.benchmark-selector {
  display: flex;
  align-items: center;
}

.loading-container {
  padding: 50px;
}

.no-data {
  text-align: center;
  padding: 100px 0;
}

.no-contribution-data {
  text-align: center;
  padding: 50px 0;
}
</style>