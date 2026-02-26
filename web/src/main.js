import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'

import App from './App.vue'
import Dashboard from './views/Dashboard.vue'
import PortfolioList from './views/PortfolioList.vue'
import PortfolioDetail from './views/PortfolioDetail.vue'
import BacktestResult from './views/BacktestResult.vue'
import FundList from './views/FundList.vue'
import FundDetail from './views/FundDetail.vue'

// 路由配置
const routes = [
  { path: '/', redirect: '/portfolios' },
  { 
    path: '/', 
    component: Dashboard,
    children: [
      { path: 'portfolios', component: PortfolioList },
      { path: 'portfolios/create', component: { template: '<div class="page-content"><h2>创建投资组合</h2></div>' }},
      { path: 'portfolios/:id', component: PortfolioDetail },
      { path: 'backtest/:portfolioId', component: BacktestResult },
      { path: 'funds', component: FundList },
      { path: 'funds/:code', component: FundDetail },
      { path: 'reports', component: { template: '<div class="page-content"><h2>报告中心</h2></div>' }},
      { path: 'settings', component: { template: '<div class="page-content"><h2>设置</h2></div>' }}
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 创建应用
const app = createApp(App)

// 注册Element Plus图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

// 使用插件
app.use(router)
app.use(ElementPlus)

// 挂载应用
app.mount('#app')