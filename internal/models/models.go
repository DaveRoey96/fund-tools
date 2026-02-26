package models

import (
	"gorm.io/gorm"
	"time"
)

// Fund 基金基本信息
type Fund struct {
	ID                   uint      `gorm:"primarykey" json:"id"`
	Code                 string    `gorm:"uniqueIndex;size:20" json:"code"`       // 基金代码
	Name                 string    `gorm:"size:100" json:"name"`                  // 基金名称
	FullName             string    `gorm:"size:200" json:"full_name"`             // 基金全称
	Type                 string    `gorm:"size:50" json:"type"`                   // 基金类型
	Company              string    `gorm:"size:100" json:"company"`               // 基金公司
	Custodian            string    `gorm:"size:100" json:"custodian"`             // 基金托管人
	Manager              string    `gorm:"size:100" json:"manager"`               // 基金经理人
	Established          time.Time `json:"established"`                           // 成立日期
	AssetScale           string    `gorm:"size:50" json:"asset_scale"`            // 资产规模
	ShareScale           string    `gorm:"size:50" json:"share_scale"`            // 份额规模
	IssueDate            time.Time `json:"issue_date"`                            // 发行日期
	ManagementFee        string    `gorm:"size:20" json:"management_fee"`         // 管理费率
	CustodianFee         string    `gorm:"size:20" json:"custodian_fee"`          // 托管费率
	ServiceFee           string    `gorm:"size:20" json:"service_fee"`            // 销售服务费率
	MaxSubscribeFee      string    `gorm:"size:20" json:"max_subscribe_fee"`      // 最高认购费率
	PerformanceBenchmark string    `gorm:"size:200" json:"performance_benchmark"` // 业绩比较基准
	TrackingTarget       string    `gorm:"size:200" json:"tracking_target"`       // 跟踪标的
	DividendHistory      string    `gorm:"size:100" json:"dividend_history"`      // 成立来分红
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// FundNav 基金净值数据
type FundNav struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	FundCode  string    `gorm:"index;size:20" json:"fund_code"` // 基金代码
	Date      time.Time `gorm:"index" json:"date"`              // 日期
	Nav       float64   `json:"nav"`                            // 单位净值
	AccNav    float64   `json:"acc_nav"`                        // 累计净值
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Portfolio 投资组合
type Portfolio struct {
	ID            uint              `gorm:"primarykey" json:"id"`
	Name          string            `gorm:"size:100" json:"name"`          // 组合名称
	Description   string            `json:"description"`                   // 组合描述
	Type          string            `gorm:"size:20" json:"type"`           // 组合类型: free(自由组合), asset_allocation(资产配置)
	RebalanceFreq string            `gorm:"size:20" json:"rebalance_freq"` // 再平衡频率: none, quarterly, semiannual, annual
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Positions     []Position        `gorm:"foreignKey:PortfolioID" json:"positions,omitempty"`
	Assets        []AssetAllocation `gorm:"foreignKey:PortfolioID" json:"assets,omitempty"`
}

// Position 组合持仓（自由组合使用）
type Position struct {
	ID            uint      `gorm:"primarykey" json:"id"`
	PortfolioID   uint      `gorm:"index" json:"portfolio_id"`     // 组合ID
	FundCode      string    `gorm:"size:20" json:"fund_code"`      // 基金代码
	FundName      string    `gorm:"size:100" json:"fund_name"`     // 基金名称
	Weight        float64   `json:"weight"`                        // 权重比例 (0-1)
	RebalanceFreq string    `gorm:"size:20" json:"rebalance_freq"` // 再平衡频率
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AssetAllocation 资产配置（资产配置组合使用）
type AssetAllocation struct {
	ID            uint        `gorm:"primarykey" json:"id"`
	PortfolioID   uint        `gorm:"index" json:"portfolio_id"`     // 组合ID
	AssetName     string      `gorm:"size:50" json:"asset_name"`     // 资产名称: 权益/债券/现金/黄金
	AssetWeight   float64     `json:"asset_weight"`                  // 资产目标比例 (0-1)
	Strategy      string      `gorm:"size:20" json:"strategy"`       // 池内策略: fixed, valuation, opencode
	RebalanceFreq string      `gorm:"size:20" json:"rebalance_freq"` // 再平衡频率: none, quarterly, semiannual, annual
	CreatedAt     time.Time   `json:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at"`
	Funds         []AssetFund `gorm:"foreignKey:AssetID" json:"funds,omitempty"`
}

// AssetFund 资产内的基金
type AssetFund struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	AssetID   uint      `gorm:"index" json:"asset_id"`     // 资产配置ID
	FundCode  string    `gorm:"size:20" json:"fund_code"`  // 基金代码
	FundName  string    `gorm:"size:100" json:"fund_name"` // 基金名称
	Weight    float64   `json:"weight"`                    // 在该资产内的权重 (0-1)
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Backtest 回测记录
type Backtest struct {
	ID                    uint               `gorm:"primarykey" json:"id"`
	PortfolioID           uint               `gorm:"index" json:"portfolio_id"` // 组合ID
	StartDate             time.Time          `json:"start_date"`                // 回测开始日期
	EndDate               time.Time          `json:"end_date"`                  // 回测结束日期
	InitialCash           float64            `json:"initial_cash"`              // 初始资金
	FinalValue            float64            `json:"final_value"`               // 最终价值
	TotalReturn           float64            `json:"total_return"`              // 总收益率
	TotalProfit           float64            `json:"total_profit"`              // 累计收益金额
	AnnualReturn          float64            `json:"annual_return"`             // 年化收益率
	Volatility            float64            `json:"volatility"`                // 波动率
	MaxDrawdown           float64            `json:"max_drawdown"`              // 最大回撤
	SharpeRatio           float64            `json:"sharpe_ratio"`              // 夏普比率
	Benchmark             string             `gorm:"size:20" json:"benchmark"`  // 对标指数代码
	BenchmarkReturn       float64            `json:"benchmark_return"`          // 基准收益率
	Alpha                 float64            `json:"alpha"`                     // 阿尔法
	Beta                  float64            `json:"beta"`                      // 贝塔
	FundContributionsJSON string             `gorm:"type:text" json:"-"`        // 基金贡献JSON
	CreatedAt             time.Time          `json:"created_at"`
	UpdatedAt             time.Time          `json:"updated_at"`
	Results               []BacktestResult   `gorm:"foreignKey:BacktestID" json:"results"`
	FundContributions     []FundContribution `gorm:"-" json:"fund_contributions"`
}

type FundContribution struct {
	FundCode     string  `json:"fund_code"`
	FundName     string  `json:"fund_name"`
	Weight       float64 `json:"weight"`
	Contribution float64 `json:"contribution"`
}

// BacktestResult 回测结果
type BacktestResult struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	BacktestID      uint      `gorm:"index" json:"backtest_id"`
	Date            time.Time `gorm:"index" json:"date"`
	PortfolioValue  float64   `json:"portfolio_value"`  // 组合价值
	BenchmarkValue  float64   `json:"benchmark_value"`  // 基准指数价值
	TotalReturn     float64   `json:"total_return"`     // 累计收益率
	BenchmarkReturn float64   `json:"benchmark_return"` // 基准收益率
	CreatedAt       time.Time `json:"created_at"`
}

// Index 指数数据
type Index struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Code      string    `gorm:"uniqueIndex;size:20" json:"code"` // 指数代码
	Name      string    `gorm:"size:100" json:"name"`            // 指数名称
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IndexNav 指数净值数据
type IndexNav struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	IndexCode string    `gorm:"index;size:20" json:"index_code"` // 指数代码
	Date      time.Time `gorm:"index" json:"date"`               // 日期
	Value     float64   `json:"value"`                           // 指数值
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 实现自定义表名
func (Fund) TableName() string {
	return "funds"
}

func (FundNav) TableName() string {
	return "fund_navs"
}

func (Portfolio) TableName() string {
	return "portfolios"
}

func (Position) TableName() string {
	return "positions"
}

func (Backtest) TableName() string {
	return "backtests"
}

func (BacktestResult) TableName() string {
	return "backtest_results"
}

func (Index) TableName() string {
	return "indexes"
}

func (IndexNav) TableName() string {
	return "index_navs"
}

// Migrate 数据库迁移
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Fund{},
		&FundNav{},
		&Portfolio{},
		&Position{},
		&AssetAllocation{},
		&AssetFund{},
		&Backtest{},
		&BacktestResult{},
		&Index{},
		&IndexNav{},
	)
}
