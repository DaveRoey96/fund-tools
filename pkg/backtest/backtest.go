package backtest

import (
	"aip-tools/internal/models"
	"aip-tools/internal/services"
	"aip-tools/pkg/fundapi"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log"
	"sort"
	"time"
)

// BacktestService 回测服务
type BacktestService struct {
	db          *gorm.DB
	dataService *services.DataService
	fundAPI     *fundapi.FundAPIClient
}

// BacktestRequest 回测请求参数
type BacktestRequest struct {
	PortfolioID uint      `json:"portfolio_id"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	InitialCash float64   `json:"initial_cash"`
	Benchmark   string    `json:"benchmark"` // 基准指数代码
}

// BacktestResult 回测结果
type BacktestResult struct {
	PortfolioID       uint               `json:"portfolio_id"`
	StartDate         time.Time          `json:"start_date"`
	EndDate           time.Time          `json:"end_date"`
	InitialCash       float64            `json:"initial_cash"`
	FinalValue        float64            `json:"final_value"`
	TotalReturn       float64            `json:"total_return"`     // 总收益率
	TotalProfit       float64            `json:"total_profit"`     // 累计收益金额
	AnnualReturn      float64            `json:"annual_return"`    // 年化收益率
	Volatility        float64            `json:"volatility"`       // 波动率
	MaxDrawdown       float64            `json:"max_drawdown"`     // 最大回撤
	SharpeRatio       float64            `json:"sharpe_ratio"`     // 夏普比率
	BenchmarkReturn   float64            `json:"benchmark_return"` // 基准收益率
	Alpha             float64            `json:"alpha"`            // 阿尔法
	Beta              float64            `json:"beta"`             // 贝塔
	DailyReturns      []DailyReturn      `json:"daily_returns"`
	FundContributions []FundContribution `json:"fund_contributions"`
}

// DailyReturn 日度收益数据
type DailyReturn struct {
	Date            time.Time `json:"date"`
	PortfolioValue  float64   `json:"portfolio_value"`
	PortfolioReturn float64   `json:"portfolio_return"`
	BenchmarkValue  float64   `json:"benchmark_value"`
	BenchmarkReturn float64   `json:"benchmark_return"`
}

// FundContribution 基金收益贡献
type FundContribution struct {
	FundCode     string  `json:"fund_code"`
	FundName     string  `json:"fund_name"`
	Weight       float64 `json:"weight"`
	Contribution float64 `json:"contribution"`
}

// NewBacktestService 创建新的回测服务
func NewBacktestService(db *gorm.DB) *BacktestService {
	return &BacktestService{
		db:          db,
		dataService: services.NewDataService(db),
		fundAPI:     fundapi.NewFundAPIClient(),
	}
}

// RunBacktest 执行回测
func (s *BacktestService) RunBacktest(req BacktestRequest) (*BacktestResult, error) {
	// 验证参数
	if req.InitialCash <= 0 {
		return nil, errors.New("初始资金必须大于0")
	}

	if req.StartDate.After(req.EndDate) {
		return nil, errors.New("开始日期不能晚于结束日期")
	}

	// 获取组合信息
	portfolio, err := s.getPortfolioWithPositions(req.PortfolioID)
	if err != nil {
		return nil, err
	}

	// 验证权重
	isValid, totalWeight, err := s.validatePortfolioWeights(portfolio)
	if err != nil {
		return nil, err
	}
	if !isValid {
		return nil, fmt.Errorf("组合权重不正确，总和为: %.1f%%", totalWeight*100)
	}

	// 获取基金净值数据
	fundNavs, err := s.getFundNavData(portfolio, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	// 获取基准指数数据
	benchmarkNavs, err := s.getIndexNavData(req.Benchmark, req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	// 执行回测计算
	result, err := s.calculateBacktest(portfolio, req, fundNavs, benchmarkNavs)
	if err != nil {
		return nil, err
	}

	// 保存回测结果到数据库
	if err := s.saveBacktestResult(req, result); err != nil {
		return nil, err
	}

	return result, nil
}

// getPortfolioWithPositions 获取组合及其持仓
func (s *BacktestService) getPortfolioWithPositions(portfolioID uint) (*models.Portfolio, error) {
	var portfolio models.Portfolio
	if err := s.db.Preload("Positions").First(&portfolio, portfolioID).Error; err != nil {
		return nil, err
	}

	// 如果是资产配置组合，也加载资产配置
	if portfolio.Type == "asset_allocation" {
		var assets []models.AssetAllocation
		if err := s.db.Where("portfolio_id = ?", portfolioID).Find(&assets).Error; err != nil {
			return nil, err
		}
		// 加载每个资产下的基金
		for i := range assets {
			var funds []models.AssetFund
			if err := s.db.Where("asset_id = ?", assets[i].ID).Find(&funds).Error; err != nil {
				return nil, err
			}
			assets[i].Funds = funds
		}
		portfolio.Assets = assets
	}

	return &portfolio, nil
}

// validatePortfolioWeights 验证组合权重
func (s *BacktestService) validatePortfolioWeights(portfolio *models.Portfolio) (bool, float64, error) {
	totalWeight := 0.0

	// 如果是资产配置组合，检查大类资产权重
	if portfolio.Type == "asset_allocation" && len(portfolio.Assets) > 0 {
		for _, asset := range portfolio.Assets {
			totalWeight += asset.AssetWeight
		}
	} else {
		// 自由组合，检查持仓权重
		for _, position := range portfolio.Positions {
			totalWeight += position.Weight
		}
	}

	isValid := totalWeight >= 0.99 && totalWeight <= 1.01
	return isValid, totalWeight, nil
}

// getFundNavData 获取基金净值数据
func (s *BacktestService) getFundNavData(portfolio *models.Portfolio, startDate, endDate time.Time) (map[string][]models.FundNav, error) {
	fundNavs := make(map[string][]models.FundNav)

	// 提取基金代码列表
	var fundCodes []string

	// 如果是资产配置组合，从资产中获取基金代码
	if portfolio.Type == "asset_allocation" && len(portfolio.Assets) > 0 {
		for _, asset := range portfolio.Assets {
			for _, fund := range asset.Funds {
				fundCodes = append(fundCodes, fund.FundCode)
			}
		}
	} else {
		// 自由组合，从持仓中获取基金代码
		for _, position := range portfolio.Positions {
			fundCodes = append(fundCodes, position.FundCode)
		}
	}

	// 获取每个基金的净值数据（直接从API获取）
	for _, fundCode := range fundCodes {
		navData, err := s.dataService.GetFundNavData(fundCode, startDate, endDate)
		if err != nil {
			return nil, fmt.Errorf("获取基金%s净值数据失败: %v", fundCode, err)
		}
		fundNavs[fundCode] = navData
	}

	return fundNavs, nil
}

// getIndexNavData 获取指数数据
func (s *BacktestService) getIndexNavData(indexCode string, startDate, endDate time.Time) ([]fundapi.IndexData, error) {
	return s.fundAPI.GetIndexHistory(indexCode, startDate, endDate)
}

// calculateBacktest 执行回测计算
func (s *BacktestService) calculateBacktest(portfolio *models.Portfolio, req BacktestRequest, fundNavs map[string][]models.FundNav, benchmarkNavs []fundapi.IndexData) (*BacktestResult, error) {
	// 按日期排序所有数据
	dates := s.getTradingDates(fundNavs, benchmarkNavs)

	// 初始化结果
	result := &BacktestResult{
		PortfolioID:       req.PortfolioID,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		InitialCash:       req.InitialCash,
		DailyReturns:      make([]DailyReturn, 0),
		FundContributions: make([]FundContribution, 0),
	}

	// 初始化基金持仓价值
	fundHoldings := make(map[string]float64)
	fundInitialNavs := make(map[string]float64) // 记录每个基金的初始净值
	fundFinalNavs := make(map[string]float64)   // 记录每个基金的最终净值

	// 根据组合类型初始化持仓
	if portfolio.Type == "asset_allocation" && len(portfolio.Assets) > 0 {
		// 资产配置组合
		for _, asset := range portfolio.Assets {
			assetValue := req.InitialCash * asset.AssetWeight // 资产的总价值
			for _, fund := range asset.Funds {
				fundHoldings[fund.FundCode] = assetValue * fund.Weight
				result.FundContributions = append(result.FundContributions, FundContribution{
					FundCode: fund.FundCode,
					FundName: fund.FundName,
					Weight:   asset.AssetWeight * fund.Weight, // 绝对权重
				})
				// 记录净值
				if navs, exists := fundNavs[fund.FundCode]; exists && len(navs) > 0 {
					var initialNav, finalNav float64
					var initialDate, finalDate time.Time
					for _, nav := range navs {
						if initialDate.IsZero() || nav.Date.Before(initialDate) {
							initialDate = nav.Date
							initialNav = nav.Nav
						}
						if finalDate.IsZero() || nav.Date.After(finalDate) {
							finalDate = nav.Date
							finalNav = nav.Nav
						}
					}
					fundInitialNavs[fund.FundCode] = initialNav
					fundFinalNavs[fund.FundCode] = finalNav
				}
			}
		}
	} else {
		// 自由组合
		for _, position := range portfolio.Positions {
			fundHoldings[position.FundCode] = req.InitialCash * position.Weight
			result.FundContributions = append(result.FundContributions, FundContribution{
				FundCode: position.FundCode,
				FundName: position.FundName,
				Weight:   position.Weight,
			})
			// 记录初始净值和最终净值
			if navs, exists := fundNavs[position.FundCode]; exists && len(navs) > 0 {
				var initialNav float64
				var initialDate time.Time
				var finalNav float64
				var finalDate time.Time

				for _, nav := range navs {
					if initialDate.IsZero() || nav.Date.Before(initialDate) {
						initialDate = nav.Date
						initialNav = nav.Nav
					}
					if finalDate.IsZero() || nav.Date.After(finalDate) {
						finalDate = nav.Date
						finalNav = nav.Nav
					}
				}
				fundInitialNavs[position.FundCode] = initialNav
				fundFinalNavs[position.FundCode] = finalNav
				log.Printf("基金 %s 初始净值: %.4f, 最终净值: %.4f", position.FundCode, initialNav, finalNav)
			} else {
				log.Printf("警告: 基金 %s 没有净值数据", position.FundCode)
			}
		}
	}

	log.Printf("交易日期数量: %d", len(dates))

	// 初始基准价值
	initialBenchmarkValue := benchmarkNavs[0].Value
	currentBenchmarkValue := initialBenchmarkValue

	// 逐日计算
	for i, date := range dates {
		portfolioValue := 0.0
		fundValuesSum := 0.0
		fundValuesCount := 0

		// 计算每个基金的当日价值
		for fundCode, navs := range fundNavs {
			// 使用最近的有效净值数据
			navValue := s.getNavForDateOrBefore(navs, date)
			if navValue > 0 {
				// 使用记录的初始净值计算增长因子
				if initialNav, exists := fundInitialNavs[fundCode]; exists && initialNav > 0 {
					growthFactor := navValue / initialNav
					fundHoldings[fundCode] = req.InitialCash * getFundWeight(portfolio, fundCode) * growthFactor
					fundValuesSum += fundHoldings[fundCode]
					fundValuesCount++
				}
			}
		}

		// 计算组合价值
		if fundValuesCount > 0 {
			// 如果有基金数据，使用计算出的组合价值
			portfolioValue = fundValuesSum
		} else if i == 0 {
			// 第一个数据点，使用初始资金
			portfolioValue = req.InitialCash
		} else {
			// 没有基金数据，使用前一天的组合价值
			portfolioValue = result.DailyReturns[i-1].PortfolioValue
		}

		// 计算基准价值
		benchmarkValue := s.getIndexValueForDateOrBefore(benchmarkNavs, date)
		if benchmarkValue > 0 {
			benchmarkGrowth := benchmarkValue / initialBenchmarkValue
			currentBenchmarkValue = req.InitialCash * benchmarkGrowth
		} else if i > 0 {
			// 没有指数数据，使用前一天的基准价值
			currentBenchmarkValue = result.DailyReturns[i-1].BenchmarkValue
		}

		// 计算日收益
		var portfolioReturn, benchmarkReturn float64
		if i > 0 {
			prevPortfolioValue := result.DailyReturns[i-1].PortfolioValue
			prevBenchmarkValue := result.DailyReturns[i-1].BenchmarkValue
			if prevPortfolioValue > 0 {
				portfolioReturn = (portfolioValue - prevPortfolioValue) / prevPortfolioValue
			}
			if prevBenchmarkValue > 0 {
				benchmarkReturn = (currentBenchmarkValue - prevBenchmarkValue) / prevBenchmarkValue
			}
		}

		result.DailyReturns = append(result.DailyReturns, DailyReturn{
			Date:            date,
			PortfolioValue:  portfolioValue,
			PortfolioReturn: portfolioReturn,
			BenchmarkValue:  currentBenchmarkValue,
			BenchmarkReturn: benchmarkReturn,
		})
	}

	// 计算最终统计指标
	s.calculateStatistics(result, benchmarkNavs)

	// 计算基金贡献度
	s.calculateFundContributions(result, portfolio, fundInitialNavs, fundFinalNavs)

	result.FinalValue = result.DailyReturns[len(result.DailyReturns)-1].PortfolioValue
	result.TotalReturn = (result.FinalValue - req.InitialCash) / req.InitialCash
	result.TotalProfit = result.FinalValue - req.InitialCash // 累计收益金额

	return result, nil
}

// getTradingDates 获取交易日期
func (s *BacktestService) getTradingDates(fundNavs map[string][]models.FundNav, benchmarkNavs []fundapi.IndexData) []time.Time {
	// 使用日期字符串作为键，确保只按日期去重，忽略时间部分
	dateMap := make(map[string]time.Time)

	// 收集所有基金的日期
	fundDateCount := 0
	for fundCode, navs := range fundNavs {
		for _, nav := range navs {
			// 只保留日期部分
			dateOnly := time.Date(nav.Date.Year(), nav.Date.Month(), nav.Date.Day(), 0, 0, 0, 0, time.UTC)
			dateKey := dateOnly.Format("2006-01-02")
			if _, exists := dateMap[dateKey]; !exists {
				dateMap[dateKey] = dateOnly
				fundDateCount++
			}
		}
		log.Printf("基金 %s 提供了 %d 个唯一日期", fundCode, len(navs))
	}

	// 收集基准指数的日期
	indexDateCount := 0
	for _, indexData := range benchmarkNavs {
		// 只保留日期部分
		dateOnly := time.Date(indexData.Date.Year(), indexData.Date.Month(), indexData.Date.Day(), 0, 0, 0, 0, time.UTC)
		dateKey := dateOnly.Format("2006-01-02")
		if _, exists := dateMap[dateKey]; !exists {
			dateMap[dateKey] = dateOnly
			indexDateCount++
		}
	}

	// 转换为切片并排序
	dates := make([]time.Time, 0, len(dateMap))
	for _, date := range dateMap {
		dates = append(dates, date)
	}

	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})

	log.Printf("交易日期数量: %d, 基金提供的唯一日期: %d, 指数提供的唯一日期: %d, 日期范围: %s 到 %s",
		len(dates), fundDateCount, indexDateCount,
		dates[0].Format("2006-01-02"), dates[len(dates)-1].Format("2006-01-02"))

	return dates
}

// getNavForDate 获取指定日期的净值
func (s *BacktestService) getNavForDate(navs []models.FundNav, date time.Time) float64 {
	for _, nav := range navs {
		if nav.Date.Equal(date) {
			return nav.Nav
		}
	}
	return 0
}

// getNavForDateOrBefore 获取指定日期或之前最近的净值
func (s *BacktestService) getNavForDateOrBefore(navs []models.FundNav, date time.Time) float64 {
	// 标准化日期，只保留日期部分
	targetDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	// 先尝试精确匹配
	for _, nav := range navs {
		navDate := time.Date(nav.Date.Year(), nav.Date.Month(), nav.Date.Day(), 0, 0, 0, 0, time.UTC)
		if navDate.Equal(targetDate) {
			return nav.Nav
		}
	}

	// 如果没有精确匹配，找之前最近的日期
	var latestNav float64
	var latestDate time.Time
	for _, nav := range navs {
		navDate := time.Date(nav.Date.Year(), nav.Date.Month(), nav.Date.Day(), 0, 0, 0, 0, time.UTC)
		if navDate.Before(targetDate) && (latestDate.IsZero() || navDate.After(latestDate)) {
			latestDate = navDate
			latestNav = nav.Nav
		}
	}

	return latestNav
}

// getInitialNav 获取初始净值
func (s *BacktestService) getInitialNav(navs []models.FundNav) float64 {
	if len(navs) == 0 {
		return 0
	}
	return navs[0].Nav
}

// getIndexValueForDate 获取指定日期的指数值
func (s *BacktestService) getIndexValueForDate(indexNavs []fundapi.IndexData, date time.Time) float64 {
	for _, indexData := range indexNavs {
		if indexData.Date.Equal(date) {
			return indexData.Value
		}
	}
	return 0
}

// getIndexValueForDateOrBefore 获取指定日期或之前最近的指数值
func (s *BacktestService) getIndexValueForDateOrBefore(indexNavs []fundapi.IndexData, date time.Time) float64 {
	// 标准化日期，只保留日期部分
	targetDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)

	// 先尝试精确匹配
	for _, indexData := range indexNavs {
		indexDate := time.Date(indexData.Date.Year(), indexData.Date.Month(), indexData.Date.Day(), 0, 0, 0, 0, time.UTC)
		if indexDate.Equal(targetDate) {
			return indexData.Value
		}
	}

	// 如果没有精确匹配，找之前最近的日期
	var latestValue float64
	var latestDate time.Time
	for _, indexData := range indexNavs {
		indexDate := time.Date(indexData.Date.Year(), indexData.Date.Month(), indexData.Date.Day(), 0, 0, 0, 0, time.UTC)
		if indexDate.Before(targetDate) && (latestDate.IsZero() || indexDate.After(latestDate)) {
			latestDate = indexDate
			latestValue = indexData.Value
		}
	}

	return latestValue
}

// getFundWeight 获取基金权重（支持自由组合和资产配置组合）
func getFundWeight(portfolio *models.Portfolio, fundCode string) float64 {
	// 如果是资产配置组合，计算资产的绝对权重
	if portfolio.Type == "asset_allocation" && len(portfolio.Assets) > 0 {
		for _, asset := range portfolio.Assets {
			for _, fund := range asset.Funds {
				if fund.FundCode == fundCode {
					// 资产权重 × 基金在资产内的权重
					return asset.AssetWeight * fund.Weight
				}
			}
		}
		return 0
	}

	// 自由组合，直接返回持仓权重
	for _, position := range portfolio.Positions {
		if position.FundCode == fundCode {
			return position.Weight
		}
	}
	return 0
}

// getAssetFundWeight 获取基金在资产内的权重
func getAssetFundWeight(portfolio *models.Portfolio, assetName, fundCode string) float64 {
	if portfolio.Type != "asset_allocation" || len(portfolio.Assets) == 0 {
		return 0
	}
	for _, asset := range portfolio.Assets {
		if asset.AssetName == assetName {
			for _, fund := range asset.Funds {
				if fund.FundCode == fundCode {
					return fund.Weight
				}
			}
		}
	}
	return 0
}

// calculateStatistics 计算统计指标
func (s *BacktestService) calculateStatistics(result *BacktestResult, benchmarkNavs []fundapi.IndexData) {
	if len(result.DailyReturns) == 0 {
		return
	}

	// 年化收益率
	days := result.EndDate.Sub(result.StartDate).Hours() / 24
	if days > 0 {
		result.AnnualReturn = result.TotalReturn * 365 / days
	}

	// 波动率
	if len(result.DailyReturns) > 1 {
		// 先计算平均收益率
		meanReturn := 0.0
		for _, dailyReturn := range result.DailyReturns {
			meanReturn += dailyReturn.PortfolioReturn
		}
		meanReturn /= float64(len(result.DailyReturns))

		// 计算方差
		variance := 0.0
		for _, dailyReturn := range result.DailyReturns {
			diff := dailyReturn.PortfolioReturn - meanReturn
			variance += diff * diff
		}
		variance /= float64(len(result.DailyReturns) - 1)
		result.Volatility = variance * 252 // 年化波动率
	}

	// 最大回撤
	maxDrawdown := 0.0
	peakValue := result.InitialCash
	for _, dailyReturn := range result.DailyReturns {
		if dailyReturn.PortfolioValue > peakValue {
			peakValue = dailyReturn.PortfolioValue
		}
		drawdown := (peakValue - dailyReturn.PortfolioValue) / peakValue
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}
	}
	result.MaxDrawdown = maxDrawdown

	// 夏普比率 (假设无风险利率为3%)
	riskFreeRate := 0.03
	if result.Volatility > 0 {
		result.SharpeRatio = (result.AnnualReturn - riskFreeRate) / result.Volatility
	}

	// 基准收益率
	if len(benchmarkNavs) > 0 {
		initialValue := benchmarkNavs[0].Value
		finalValue := benchmarkNavs[len(benchmarkNavs)-1].Value
		result.BenchmarkReturn = (finalValue - initialValue) / initialValue
	}

	// 阿尔法和贝塔 (简化计算)
	result.Alpha = result.AnnualReturn - result.BenchmarkReturn
	result.Beta = 1.0 // 简化处理
}

// calculateFundContributions 计算基金贡献度
func (s *BacktestService) calculateFundContributions(result *BacktestResult, portfolio *models.Portfolio, fundInitialNavs, fundFinalNavs map[string]float64) {
	// 清空现有贡献度数据
	result.FundContributions = make([]FundContribution, 0)

	// 如果是资产配置组合
	if portfolio.Type == "asset_allocation" && len(portfolio.Assets) > 0 {
		for _, asset := range portfolio.Assets {
			for _, fund := range asset.Funds {
				initialNav, initialExists := fundInitialNavs[fund.FundCode]
				finalNav, finalExists := fundFinalNavs[fund.FundCode]

				absoluteWeight := asset.AssetWeight * fund.Weight

				if initialExists && finalExists && initialNav > 0 {
					fundReturn := (finalNav - initialNav) / initialNav
					contribution := fundReturn * absoluteWeight

					result.FundContributions = append(result.FundContributions, FundContribution{
						FundCode:     fund.FundCode,
						FundName:     fund.FundName,
						Weight:       absoluteWeight,
						Contribution: contribution,
					})

					log.Printf("资产配置 - 基金 %s 收益率: %.4f, 权重: %.2f, 贡献: %.4f",
						fund.FundCode, fundReturn, absoluteWeight, contribution)
				} else {
					result.FundContributions = append(result.FundContributions, FundContribution{
						FundCode: fund.FundCode,
						FundName: fund.FundName,
						Weight:   absoluteWeight,
					})
					log.Printf("警告: 基金 %s 缺少净值数据，无法计算贡献度", fund.FundCode)
				}
			}
		}
		return
	}

	// 自由组合
	for _, position := range portfolio.Positions {
		initialNav, initialExists := fundInitialNavs[position.FundCode]
		finalNav, finalExists := fundFinalNavs[position.FundCode]

		if initialExists && finalExists && initialNav > 0 {
			fundReturn := (finalNav - initialNav) / initialNav
			contribution := fundReturn * position.Weight

			result.FundContributions = append(result.FundContributions, FundContribution{
				FundCode:     position.FundCode,
				FundName:     position.FundName,
				Weight:       position.Weight,
				Contribution: contribution,
			})

			log.Printf("基金 %s 收益率: %.4f, 权重: %.2f, 贡献: %.4f",
				position.FundCode, fundReturn, position.Weight, contribution)
		} else {
			result.FundContributions = append(result.FundContributions, FundContribution{
				FundCode: position.FundCode,
				FundName: position.FundName,
				Weight:   position.Weight,
			})
			log.Printf("警告: 基金 %s 缺少净值数据，无法计算贡献度", position.FundCode)
		}
	}
}

// saveBacktestResult 保存回测结果
func (s *BacktestService) saveBacktestResult(req BacktestRequest, result *BacktestResult) error {
	contributionsJSON, _ := json.Marshal(result.FundContributions)

	return s.db.Transaction(func(tx *gorm.DB) error {
		// 创建回测记录
		backtest := &models.Backtest{
			PortfolioID:           req.PortfolioID,
			StartDate:             req.StartDate,
			EndDate:               req.EndDate,
			InitialCash:           req.InitialCash,
			FinalValue:            result.FinalValue,
			TotalReturn:           result.TotalReturn,
			TotalProfit:           result.TotalProfit,
			AnnualReturn:          result.AnnualReturn,
			Volatility:            result.Volatility,
			MaxDrawdown:           result.MaxDrawdown,
			SharpeRatio:           result.SharpeRatio,
			Benchmark:             req.Benchmark,
			BenchmarkReturn:       result.BenchmarkReturn,
			Alpha:                 result.Alpha,
			Beta:                  result.Beta,
			FundContributionsJSON: string(contributionsJSON),
		}

		if err := tx.Create(backtest).Error; err != nil {
			return err
		}

		// 保存每日结果
		for _, dailyReturn := range result.DailyReturns {
			backtestResult := &models.BacktestResult{
				BacktestID:      backtest.ID,
				Date:            dailyReturn.Date,
				PortfolioValue:  dailyReturn.PortfolioValue,
				BenchmarkValue:  dailyReturn.BenchmarkValue,
				TotalReturn:     (dailyReturn.PortfolioValue - req.InitialCash) / req.InitialCash,
				BenchmarkReturn: (dailyReturn.BenchmarkValue - req.InitialCash) / req.InitialCash,
			}

			if err := tx.Create(backtestResult).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetBacktestHistory 获取回测历史
func (s *BacktestService) GetBacktestHistory(portfolioID uint) ([]models.Backtest, error) {
	var backtests []models.Backtest
	if err := s.db.Preload("Results").Where("portfolio_id = ?", portfolioID).Order("created_at DESC").Find(&backtests).Error; err != nil {
		return nil, err
	}

	for i := range backtests {
		if backtests[i].FundContributionsJSON != "" {
			json.Unmarshal([]byte(backtests[i].FundContributionsJSON), &backtests[i].FundContributions)
		}
	}

	return backtests, nil
}
