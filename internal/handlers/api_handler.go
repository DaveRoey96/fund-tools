package handlers

import (
	"aip-tools/internal/models"
	"aip-tools/internal/services"
	"aip-tools/pkg/backtest"
	"aip-tools/pkg/fundapi"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIHandler API处理器
type APIHandler struct {
	db               *gorm.DB
	portfolioService *services.PortfolioService
	backtestService  *backtest.BacktestService
	dataService      *services.DataService
	fundAPIClient    *fundapi.FundAPIClient
}

// NewAPIHandler 创建新的API处理器
func NewAPIHandler(db *gorm.DB) *APIHandler {
	return &APIHandler{
		db:               db,
		portfolioService: services.NewPortfolioService(db),
		backtestService:  backtest.NewBacktestService(db),
		dataService:      services.NewDataService(db),
		fundAPIClient:    fundapi.NewFundAPIClient(),
	}
}

// CreatePortfolio 创建投资组合
func (h *APIHandler) CreatePortfolio(c *gin.Context) {
	var req struct {
		Name          string `json:"name" binding:"required"`
		Description   string `json:"description"`
		Type          string `json:"type"`           // free, asset_allocation
		RebalanceFreq string `json:"rebalance_freq"` // none, quarterly, semiannual, annual
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	portfolio, err := h.portfolioService.CreatePortfolio(req.Name, req.Description, req.Type, req.RebalanceFreq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, portfolio)
}

// CopyPortfolio 复制投资组合
func (h *APIHandler) CopyPortfolio(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	c.ShouldBindJSON(&req)

	portfolio, err := h.portfolioService.CopyPortfolio(uint(id), req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, portfolio)
}

// GetPortfolio 获取投资组合
func (h *APIHandler) GetPortfolio(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	portfolio, err := h.portfolioService.GetPortfolio(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "组合不存在"})
		return
	}

	c.JSON(http.StatusOK, portfolio)
}

// ListPortfolios 获取投资组合列表
func (h *APIHandler) ListPortfolios(c *gin.Context) {
	portfolios, err := h.portfolioService.ListPortfolios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, portfolios)
}

// UpdatePortfolio 更新投资组合
func (h *APIHandler) UpdatePortfolio(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	var req struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		RebalanceFreq string `json:"rebalance_freq"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.portfolioService.UpdatePortfolio(uint(id), req.Name, req.Description, req.RebalanceFreq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeletePortfolio 删除投资组合
func (h *APIHandler) DeletePortfolio(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	if err := h.portfolioService.DeletePortfolio(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// AddPosition 添加持仓
func (h *APIHandler) AddPosition(c *gin.Context) {
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的组合ID"})
		return
	}

	var req struct {
		FundCode      string  `json:"fund_code" binding:"required"`
		FundName      string  `json:"fund_name"`
		FundType      string  `json:"fund_type"`
		FundCompany   string  `json:"fund_company"`
		Weight        float64 `json:"weight" binding:"required"`
		RebalanceFreq string  `json:"rebalance_freq"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	position, err := h.portfolioService.AddPositionWithFundInfo(uint(portfolioID), req.FundCode, req.FundName, req.FundType, req.FundCompany, req.Weight, req.RebalanceFreq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, position)
}

// UpdatePosition 更新持仓
func (h *APIHandler) UpdatePosition(c *gin.Context) {
	positionID, err := strconv.ParseUint(c.Param("position_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的持仓ID"})
		return
	}

	var req struct {
		Weight        float64 `json:"weight"`
		RebalanceFreq string  `json:"rebalance_freq"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.portfolioService.UpdatePosition(uint(positionID), req.Weight, req.RebalanceFreq); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// RemovePosition 删除持仓
func (h *APIHandler) RemovePosition(c *gin.Context) {
	positionID, err := strconv.ParseUint(c.Param("position_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的持仓ID"})
		return
	}

	if err := h.portfolioService.RemovePosition(uint(positionID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// RunBacktest 执行回测
func (h *APIHandler) RunBacktest(c *gin.Context) {
	var req struct {
		PortfolioID uint    `json:"portfolio_id" binding:"required"`
		StartDate   string  `json:"start_date" binding:"required"`
		EndDate     string  `json:"end_date" binding:"required"`
		InitialCash float64 `json:"initial_cash" binding:"required"`
		Benchmark   string  `json:"benchmark" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始日期"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束日期"})
		return
	}

	backtestReq := backtest.BacktestRequest{
		PortfolioID: req.PortfolioID,
		StartDate:   startDate,
		EndDate:     endDate,
		InitialCash: req.InitialCash,
		Benchmark:   req.Benchmark,
	}

	result, err := h.backtestService.RunBacktest(backtestReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetBacktestHistory 获取回测历史
func (h *APIHandler) GetBacktestHistory(c *gin.Context) {
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的组合ID"})
		return
	}

	backtests, err := h.backtestService.GetBacktestHistory(uint(portfolioID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, backtests)
}

// GetFundInfo 获取基金信息
func (h *APIHandler) GetFundInfo(c *gin.Context) {
	fundCode := c.Param("code")

	// 先从数据库查询
	var fund models.Fund
	if err := h.db.Where("code = ?", fundCode).First(&fund).Error; err == nil {
		// 数据库存在，直接返回
		c.JSON(http.StatusOK, fund)
		return
	}

	// 数据库不存在，从API获取
	apiFund, err := h.fundAPIClient.GetFundInfo(fundCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为数据库模型格式
	fund = models.Fund{
		Code:                 apiFund.Code,
		Name:                 apiFund.Name,
		FullName:             apiFund.FullName,
		Type:                 apiFund.Type,
		Company:              apiFund.Company,
		Custodian:            apiFund.Custodian,
		Manager:              apiFund.Manager,
		Established:          apiFund.Established,
		IssueDate:            apiFund.IssueDate,
		AssetScale:           apiFund.AssetScale,
		ShareScale:           apiFund.ShareScale,
		ManagementFee:        apiFund.ManagementFee,
		CustodianFee:         apiFund.CustodianFee,
		ServiceFee:           apiFund.ServiceFee,
		MaxSubscribeFee:      apiFund.MaxSubscribeFee,
		PerformanceBenchmark: apiFund.PerformanceBenchmark,
		TrackingTarget:       apiFund.TrackingTarget,
		DividendHistory:      apiFund.DividendHistory,
	}

	// 保存到数据库
	if err := h.db.Create(&fund).Error; err != nil {
		log.Printf("保存基金信息失败: %v", err)
	}

	c.JSON(http.StatusOK, fund)
}

// SearchFunds 搜索基金
func (h *APIHandler) SearchFunds(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "搜索关键词不能为空"})
		return
	}

	var funds []models.Fund
	if err := h.db.Where("code LIKE ? OR name LIKE ?", "%"+keyword+"%", "%"+keyword+"%").Limit(10).Find(&funds).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询数据库失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, funds)
}

// GetPopularFunds 获取热门基金
func (h *APIHandler) GetPopularFunds(c *gin.Context) {
	// 优先从数据库获取
	funds, err := h.dataService.GetFundList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果数据库为空，从API获取并存储
	if len(funds) == 0 {
		apiFunds, err := h.fundAPIClient.GetAllFunds()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// 存储到数据库
		for _, apiFund := range apiFunds {
			fund := models.Fund{
				Code:        apiFund.Code,
				Name:        apiFund.Name,
				Type:        apiFund.Type,
				Company:     apiFund.Company,
				Established: apiFund.Established,
			}
			h.db.Create(&fund)
			funds = append(funds, fund)
		}
	}

	// 返回前20个作为热门基金
	if len(funds) > 20 {
		funds = funds[:20]
	}

	c.JSON(http.StatusOK, funds)
}

// GetFundNavHistory 获取基金净值历史
func (h *APIHandler) GetFundNavHistory(c *gin.Context) {
	fundCode := c.Param("code")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始日期"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束日期"})
		return
	}

	// 获取净值数据（自动处理存储）
	fundNavs, err := h.dataService.GetFundNavData(fundCode, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, fundNavs)
}

// GetIndexHistory 获取指数历史数据
func (h *APIHandler) GetIndexHistory(c *gin.Context) {
	indexCode := c.Param("code")
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始日期"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束日期"})
		return
	}

	indexData, err := h.fundAPIClient.GetIndexHistory(indexCode, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, indexData)
}

// SyncAllFunds 同步所有基金数据到数据库
func (h *APIHandler) SyncAllFunds(c *gin.Context) {
	log.Println("开始同步所有基金数据...")
	startTime := time.Now()

	allFunds, err := h.fundAPIClient.GetAllFunds()
	if err != nil {
		log.Printf("获取基金数据失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取基金数据失败: " + err.Error()})
		return
	}

	log.Printf("获取到 %d 只基金的基本信息，耗时: %v", len(allFunds), time.Since(startTime))

	if err := h.db.Exec("DELETE FROM funds").Error; err != nil {
		log.Printf("清空基金数据失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空基金数据失败: " + err.Error()})
		return
	}

	log.Println("开始批量插入...")

	const batchSize = 500
	for i := 0; i < len(allFunds); i += batchSize {
		end := i + batchSize
		if end > len(allFunds) {
			end = len(allFunds)
		}
		batch := allFunds[i:end]

		var values []string
		var args []interface{}
		for _, f := range batch {
			if f.Code == "" {
				continue
			}

			values = append(values, "(?, ?, ?)")
			args = append(args, f.Code, f.Name, f.Type)
		}

		if len(values) > 0 {
			sql := "INSERT INTO funds (code, name, type) VALUES " + strings.Join(values, ", ")
			if err := h.db.Exec(sql, args...).Error; err != nil {
				log.Printf("插入基金数据失败: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "插入基金数据失败: " + err.Error()})
				return
			}
		}

		log.Printf("已插入 %d / %d 条", end, len(allFunds))
	}

	totalTime := time.Since(startTime)
	log.Printf("同步完成，成功插入 %d 只基金，总耗时: %v", len(allFunds), totalTime)

	c.JSON(http.StatusOK, gin.H{
		"message":  "基金数据同步成功",
		"count":    len(allFunds),
		"duration": totalTime.String(),
	})
}

// ============ 资产配置相关API ============

// CreateAssetAllocation 创建资产配置
func (h *APIHandler) CreateAssetAllocation(c *gin.Context) {
	portfolioID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的组合ID"})
		return
	}

	var req struct {
		AssetName     string  `json:"asset_name" binding:"required"`
		AssetWeight   float64 `json:"asset_weight" binding:"required"`
		Strategy      string  `json:"strategy"`
		RebalanceFreq string  `json:"rebalance_freq"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	asset, err := h.portfolioService.CreateAssetAllocation(uint(portfolioID), req.AssetName, req.AssetWeight, req.Strategy, req.RebalanceFreq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

// UpdateAssetAllocation 更新资产配置
func (h *APIHandler) UpdateAssetAllocation(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("asset_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资产ID"})
		return
	}

	var req struct {
		AssetName     string  `json:"asset_name"`
		AssetWeight   float64 `json:"asset_weight"`
		Strategy      string  `json:"strategy"`
		RebalanceFreq string  `json:"rebalance_freq"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.portfolioService.UpdateAssetAllocation(uint(assetID), req.AssetName, req.AssetWeight, req.Strategy, req.RebalanceFreq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteAssetAllocation 删除资产配置
func (h *APIHandler) DeleteAssetAllocation(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("asset_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资产ID"})
		return
	}

	err = h.portfolioService.DeleteAssetAllocation(uint(assetID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// AddFundToAsset 向资产添加基金
func (h *APIHandler) AddFundToAsset(c *gin.Context) {
	assetID, err := strconv.ParseUint(c.Param("asset_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的资产ID"})
		return
	}

	var req struct {
		FundCode string  `json:"fund_code" binding:"required"`
		FundName string  `json:"fund_name"`
		Weight   float64 `json:"weight" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fund, err := h.portfolioService.AddFundToAsset(uint(assetID), req.FundCode, req.FundName, req.Weight)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, fund)
}

// UpdateAssetFund 更新资产内的基金
func (h *APIHandler) UpdateAssetFund(c *gin.Context) {
	fundID, err := strconv.ParseUint(c.Param("fund_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的基金ID"})
		return
	}

	var req struct {
		Weight float64 `json:"weight" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.portfolioService.UpdateAssetFund(uint(fundID), req.Weight)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteAssetFund 删除资产内的基金
func (h *APIHandler) DeleteAssetFund(c *gin.Context) {
	fundID, err := strconv.ParseUint(c.Param("fund_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的基金ID"})
		return
	}

	err = h.portfolioService.DeleteAssetFund(uint(fundID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
