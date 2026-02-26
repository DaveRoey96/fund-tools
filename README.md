# 基金工具

一个基于 Go 和 Vue 的基金投资组合回测分析工具，支持组合构建、历史回测、收益分析和可视化展示。

## 功能特性

### 核心功能
- ✅ **组合管理**: 创建和管理多个基金投资组合
- ✅ **自由组合**: 按比例添加基金建立组合
- ✅ **资产配置组合**: 按大类资产（股票/债券/现金/黄金）配置，每类下可添加多只基金
- ✅ **历史回测**: 根据历史时间进行组合回测分析
- ✅ **定期平衡**: 支持季度/半年/年度平衡配比
- ✅ **组合复制**: 复制现有组合进行修改对比
- ✅ **基金数据**: 搜索、查看基金详细信息、净值走势
- ✅ **图表展示**: 使用 ECharts 展示回测结果
- ✅ **指数对比**: 支持沪深 300 等主流指数对比
- ✅ **收益贡献**: 计算各基金在组合中的收益贡献占比
- ✅ **数据持久化**: 使用 GORM + SQLite 存储数据
- ✅ **单文件部署**: 前端后端打包成单一可执行文件

### 技术栈

**后端**:
- Go 1.21
- Gin (Web 框架)
- GORM (ORM 框架)
- SQLite (数据库)

**前端**:
- Vue 3
- Element Plus (UI 组件库)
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
# 终端1: 启动后端服务
cd cmd/server
go run main.go

# 终端2: 启动前端开发服务器
cd web
npm run dev
```

后端服务运行在 `http://localhost:8087`
前端服务运行在 `http://localhost:3000`

### 3. 生产环境部署

#### 方式一：使用 Make（推荐）

```bash
# 构建完整应用（前端+后端打包成单一文件）
make build

# 启动服务
make run
```

#### 方式二：手动构建

```bash
# 1. 构建前端
cd web
npm run build

# 2. 复制前端文件
mkdir -p cmd/server/web_dist
cp -r web/dist/* cmd/server/web_dist/

# 3. 构建后端
cd cmd/server
go build -o ../../fund-server.exe .

# 4. 启动
cd ../..
./fund-server.exe
```

构建后的 `fund-server.exe` 是单一可执行文件（约 23MB），双击即可运行。

## 使用说明

### 投资组合

支持两种组合类型：
- **自由组合**: 随意选择基金，设置每只基金的比例
- **资产配置组合**: 按大类资产配置（股票/债券/现金/黄金），每类下可添加多只基金

### 基金数据

- 搜索基金代码或名称
- 查看基金详细信息（基金公司、托管人、经理、费率等）
- 查看净值走势图（支持 1月/3月/6月/1年/3年/全部）

### 回测分析

1. 选择组合，设置初始资金
2. 选择回测时间范围和基准指数
3. 执行回测，查看收益率、波动率、夏普比率等指标
4. 查看收益走势图和基金贡献度

## API 接口

### 投资组合
- `POST /api/v1/portfolios` - 创建组合
- `GET /api/v1/portfolios` - 获取组合列表
- `GET /api/v1/portfolios/:id` - 获取组合详情
- `PUT /api/v1/portfolios/:id` - 更新组合
- `DELETE /api/v1/portfolios/:id` - 删除组合
- `POST /api/v1/portfolios/:id/copy` - 复制组合

### 持仓管理（自由组合）
- `POST /api/v1/portfolios/:id/positions` - 添加持仓
- `PUT /api/v1/portfolios/positions/:position_id` - 更新持仓
- `DELETE /api/v1/portfolios/positions/:position_id` - 删除持仓

### 资产配置（资产配置组合）
- `POST /api/v1/portfolios/:id/assets` - 添加资产大类
- `PUT /api/v1/portfolios/assets/:asset_id` - 更新资产
- `DELETE /api/v1/portfolios/assets/:asset_id` - 删除资产
- `POST /api/v1/portfolios/assets/:asset_id/funds` - 添加基金
- `PUT /api/v1/portfolios/asset-funds/:fund_id` - 更新基金
- `DELETE /api/v1/portfolios/asset-funds/:fund_id` - 删除基金

### 回测
- `POST /api/v1/backtest/run` - 执行回测
- `GET /api/v1/backtest/history/:id` - 获取回测历史

### 基金数据
- `GET /api/v1/funds/search?keyword=xxx` - 搜索基金
- `GET /api/v1/funds/popular` - 获取热门基金
- `GET /api/v1/funds/:code` - 获取基金信息
- `GET /api/v1/funds/:code/nav` - 获取基金净值历史

### 指数数据
- `GET /api/v1/indexes/:code/nav` - 获取指数历史数据

## 项目结构

```
fund-tools/
├── cmd/server/           # 后端主程序
│   ├── main.go          # 入口文件
│   ├── web_dist/       # 嵌入的前端文件
│   └── fund_backtest.db # SQLite 数据库
├── internal/            # 内部包
│   ├── models/         # 数据模型
│   ├── services/       # 业务服务
│   └── handlers/       # API 处理器
├── pkg/                # 公共包
│   ├── fundapi/        # 基金数据 API
│   ├── backtest/       # 回测引擎
│   └── aktools/        # 东方财富数据
├── web/                # 前端项目
│   ├── src/           # 源代码
│   └── dist/         # 构建输出
├── Makefile           # 构建脚本
└── fund-server.exe    # 打包后的可执行文件
```

## 环境变量

创建 `.env` 文件配置环境变量（可选）：
```env
PORT=8087
GIN_MODE=release
```

## 注意事项

1. **数据源**: 基金数据来自天天基金网
2. **风险提示**: 投资有风险，回测结果不保证未来表现
3. **精度**: 计算结果可能存在微小误差，仅供参考

## 许可证

MIT License
