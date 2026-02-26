# 基金组合回测工具

一个基于Go和Vue的基金投资组合回测分析工具，支持组合构建、历史回测、收益分析和可视化展示。

## 功能特性

### 核心功能
- ✅ **组合管理**: 创建和管理多个基金投资组合
- ✅ **权重配置**: 支持按比例添加基金建立组合
- ✅ **历史回测**: 根据历史时间进行组合回测分析
- ✅ **定期平衡**: 支持季度/半年/年度平衡配比
- ✅ **数据源**: 集成专业基金数据API
- ✅ **图表展示**: 使用ECharts展示回测结果
- ✅ **指数对比**: 支持沪深300等主流指数对比
- ✅ **收益贡献**: 计算各基金在组合中的收益贡献占比
- ✅ **数据持久化**: 使用GORM+SQLite存储数据

### 技术栈
**后端**:
- Go 1.21
- Gin (Web框架)
- GORM (ORM框架)
- SQLite (数据库)

**前端**:
- Vue 3
- Element Plus (UI组件库)
- ECharts (图表库)
- Vite (构建工具)

## 快速开始

### 1. 安装依赖

```bash
# 安装后端依赖
go mod tidy

# 安装前端依赖
cd web
npm install
```

### 2. 启动开发环境

```bash
# 启动后端服务
cd cmd/server
go run main.go

# 启动前端开发服务器
cd web
npm run dev
```

后端服务将运行在 `http://localhost:8080`
前端服务将运行在 `http://localhost:3000`

### 3. 生产环境部署

```bash
# 构建前端
cd web
npm run build

# 启动后端服务
cd cmd/server
go run main.go
```

构建后的前端文件位于 `web/dist` 目录，后端会自动提供静态文件服务。

## 使用说明

### 创建投资组合
1. 在首页点击"创建组合"
2. 输入组合名称和描述
3. 保存组合

### 添加基金持仓
1. 进入组合详情页
2. 点击"添加基金"
3. 选择基金代码、权重比例和再平衡频率
4. 保存持仓

### 执行回测
1. 进入组合详情页
2. 点击"回测"按钮
3. 设置回测参数（时间范围、初始资金、基准指数）
4. 执行回测分析
5. 查看结果图表和指标

### 参数说明

**组合权重**:
- 支持任意比例分配
- 总和应等于100%（1.0）
- 支持小数精度（0.01）

**再平衡频率**:
- Quarterly（季度）：每季度末调整
- Semiannual（半年）：每半年末调整
- Annual（年度）：每年末调整

**支持的基准指数**:
- 000300 沪深300
- 000001 上证指数
- 399006 创业板指

## API接口

### 投资组合接口
- `POST /api/v1/portfolios` - 创建组合
- `GET /api/v1/portfolios` - 获取组合列表
- `GET /api/v1/portfolios/:id` - 获取组合详情
- `PUT /api/v1/portfolios/:id` - 更新组合
- `DELETE /api/v1/portfolios/:id` - 删除组合

### 持仓管理接口
- `POST /api/v1/portfolios/:portfolio_id/positions` - 添加持仓
- `PUT /api/v1/portfolios/positions/:position_id` - 更新持仓
- `DELETE /api/v1/portfolios/positions/:position_id` - 删除持仓

### 回测接口
- `POST /api/v1/backtest/run` - 执行回测
- `GET /api/v1/backtest/history/:portfolio_id` - 获取回测历史

### 数据接口
- `GET /api/v1/funds/popular` - 获取热门基金
- `GET /api/v1/funds/:code` - 获取基金信息
- `GET /api/v1/funds/:code/nav` - 获取基金净值历史
- `GET /api/v1/indexes/:code/nav` - 获取指数历史数据

## 数据库设计

### 核心数据表
- **funds** - 基金基本信息
- **fund_navs** - 基金净值数据
- **portfolios** - 投资组合
- **positions** - 组合持仓
- **backtests** - 回测记录
- **backtest_results** - 回测结果
- **indexes** - 指数信息
- **index_navs** - 指数净值数据

## 开发指南

### 项目结构
```
aip-tools/
├── cmd/server/          # 后端主程序
├── internal/            # 内部包
│   ├── models/         # 数据模型
│   ├── services/       # 业务服务
│   ├── handlers/       # API处理器
│   └── utils/          # 工具函数
├── pkg/                # 公共包
│   ├── fundapi/       # 基金数据API
│   ├── backtest/      # 回测引擎
│   └── charts/        # 图表生成
├── web/               # 前端项目
│   ├── src/          # 源代码
│   ├── public/       # 静态资源
│   └── dist/         # 构建输出
└── go.mod            # Go模块文件
```

### 环境变量
创建 `.env` 文件配置环境变量：
```env
PORT=8080
GIN_MODE=release
DB_PATH=fund_backtest.db
```

## 注意事项

1. **数据源**: 当前使用模拟数据，实际部署时需要集成真实的基金数据API
2. **性能**: 大量历史数据回测可能需要较长时间
3. **精度**: 计算结果可能存在微小误差，仅供参考
4. **风险**: 投资有风险，回测结果不保证未来表现

## 许可证

MIT License