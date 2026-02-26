package services

import (
	"aip-tools/internal/models"
	"errors"
	"gorm.io/gorm"
	"time"
)

// PortfolioService 投资组合服务
type PortfolioService struct {
	db *gorm.DB
}

// NewPortfolioService 创建新的投资组合服务
func NewPortfolioService(db *gorm.DB) *PortfolioService {
	return &PortfolioService{db: db}
}

// CreatePortfolio 创建投资组合
func (s *PortfolioService) CreatePortfolio(name, description, portfolioType, rebalanceFreq string) (*models.Portfolio, error) {
	rebalanceFreqVal := rebalanceFreq
	if rebalanceFreqVal == "" {
		rebalanceFreqVal = "quarterly"
	}
	portfolioTypeVal := portfolioType
	if portfolioTypeVal == "" {
		portfolioTypeVal = "free"
	}
	portfolio := &models.Portfolio{
		Name:          name,
		Description:   description,
		Type:          portfolioTypeVal,
		RebalanceFreq: rebalanceFreqVal,
	}

	if err := s.db.Create(portfolio).Error; err != nil {
		return nil, err
	}

	return portfolio, nil
}

// CopyPortfolio 复制投资组合
func (s *PortfolioService) CopyPortfolio(id uint, newName string) (*models.Portfolio, error) {
	original, err := s.GetPortfolio(id)
	if err != nil {
		return nil, err
	}

	newNameVal := newName
	if newNameVal == "" {
		newNameVal = original.Name + "_副本"
	}

	newPortfolio := &models.Portfolio{
		Name:          newNameVal,
		Description:   original.Description,
		Type:          original.Type,
		RebalanceFreq: original.RebalanceFreq,
	}

	if err := s.db.Create(newPortfolio).Error; err != nil {
		return nil, err
	}

	if original.Type == "asset_allocation" && len(original.Assets) > 0 {
		for _, asset := range original.Assets {
			newAsset := models.AssetAllocation{
				PortfolioID: newPortfolio.ID,
				AssetName:   asset.AssetName,
				AssetWeight: asset.AssetWeight,
			}
			if err := s.db.Create(&newAsset).Error; err != nil {
				return nil, err
			}
			for _, fund := range asset.Funds {
				newFund := models.AssetFund{
					AssetID:  newAsset.ID,
					FundCode: fund.FundCode,
					FundName: fund.FundName,
					Weight:   fund.Weight,
				}
				if err := s.db.Create(&newFund).Error; err != nil {
					return nil, err
				}
			}
		}
	} else {
		for _, position := range original.Positions {
			newPosition := models.Position{
				PortfolioID:   newPortfolio.ID,
				FundCode:      position.FundCode,
				FundName:      position.FundName,
				Weight:        position.Weight,
				RebalanceFreq: position.RebalanceFreq,
			}
			if err := s.db.Create(&newPosition).Error; err != nil {
				return nil, err
			}
		}
	}

	return s.GetPortfolio(newPortfolio.ID)
}

// GetPortfolio 获取投资组合
func (s *PortfolioService) GetPortfolio(id uint) (*models.Portfolio, error) {
	var portfolio models.Portfolio
	if err := s.db.Preload("Positions").First(&portfolio, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("组合不存在")
		}
		return nil, err
	}

	// 加载资产配置（如果是资产配置组合）
	if portfolio.Type == "asset_allocation" {
		if err := s.db.Preload("Funds").Where("portfolio_id = ?", id).Find(&portfolio.Assets).Error; err != nil {
			return nil, err
		}
	}

	// 为每个持仓添加基金名称
	for i, position := range portfolio.Positions {
		var fund models.Fund
		if err := s.db.Where("code = ?", position.FundCode).First(&fund).Error; err == nil {
			portfolio.Positions[i].FundName = fund.Name
		}
	}

	return &portfolio, nil
}

// ListPortfolios 获取投资组合列表
func (s *PortfolioService) ListPortfolios() ([]models.Portfolio, error) {
	var portfolios []models.Portfolio
	if err := s.db.Preload("Positions").Find(&portfolios).Error; err != nil {
		return nil, err
	}

	// 为每个组合的持仓添加基金名称
	for i, portfolio := range portfolios {
		for j, position := range portfolio.Positions {
			var fund models.Fund
			if err := s.db.Where("code = ?", position.FundCode).First(&fund).Error; err == nil {
				portfolios[i].Positions[j].FundName = fund.Name
			}
		}
	}

	return portfolios, nil
}

// UpdatePortfolio 更新投资组合
func (s *PortfolioService) UpdatePortfolio(id uint, name, description, rebalanceFreq string) error {
	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if description != "" {
		updates["description"] = description
	}
	if rebalanceFreq != "" {
		updates["rebalance_freq"] = rebalanceFreq
	}

	if len(updates) == 0 {
		return nil
	}

	return s.db.Model(&models.Portfolio{}).Where("id = ?", id).Updates(updates).Error
}

// DeletePortfolio 删除投资组合
func (s *PortfolioService) DeletePortfolio(id uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 删除相关持仓
		if err := tx.Where("portfolio_id = ?", id).Delete(&models.Position{}).Error; err != nil {
			return err
		}

		// 删除组合
		if err := tx.Delete(&models.Portfolio{}, id).Error; err != nil {
			return err
		}

		return nil
	})
}

// AddPosition 添加持仓
func (s *PortfolioService) AddPosition(portfolioID uint, fundCode string, weight float64, rebalanceFreq string) (*models.Position, error) {
	return s.AddPositionWithFundInfo(portfolioID, fundCode, "", "", "", weight, rebalanceFreq)
}

// AddPositionWithFundInfo 添加持仓（带基金信息）
func (s *PortfolioService) AddPositionWithFundInfo(portfolioID uint, fundCode, fundName, fundType, fundCompany string, weight float64, rebalanceFreq string) (*models.Position, error) {
	// 验证权重
	if weight <= 0 || weight > 1 {
		return nil, errors.New("权重必须在0-1之间")
	}

	// 如果没有提供再平衡频率，从组合中获取
	if rebalanceFreq == "" {
		var portfolio models.Portfolio
		if err := s.db.First(&portfolio, portfolioID).Error; err != nil {
			return nil, errors.New("获取组合信息失败")
		}
		rebalanceFreq = portfolio.RebalanceFreq
		if rebalanceFreq == "" {
			rebalanceFreq = "quarterly"
		}
	}

	// 验证再平衡频率
	validFreqs := map[string]bool{
		"quarterly":  true,
		"semiannual": true,
		"annual":     true,
		"none":       true,
	}

	if !validFreqs[rebalanceFreq] {
		return nil, errors.New("无效的再平衡频率")
	}

	// 检查组合是否存在
	var portfolio models.Portfolio
	if err := s.db.First(&portfolio, portfolioID).Error; err != nil {
		return nil, errors.New("组合不存在")
	}

	// 检查基金是否已存在，不存在则创建
	var fund models.Fund
	if err := s.db.Where("code = ?", fundCode).First(&fund).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 基金不存在，创建新记录
			fund = models.Fund{
				Code:        fundCode,
				Type:        fundType,
				Company:     fundCompany,
				Established: time.Now(),
			}
			// 使用前端传递的基金名称
			if fundName != "" {
				fund.Name = fundName
			} else {
				fund.Name = fundCode
			}
			if err := s.db.Create(&fund).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	} else {
		// 基金已存在，更新基金信息
		if fundName != "" {
			fund.Name = fundName
		}
		if fundType != "" {
			fund.Type = fundType
		}
		if fundCompany != "" {
			fund.Company = fundCompany
		}
		if err := s.db.Save(&fund).Error; err != nil {
			return nil, err
		}
	}

	position := &models.Position{
		PortfolioID:   portfolioID,
		FundCode:      fundCode,
		FundName:      fund.Name, // 设置基金名称
		Weight:        weight,
		RebalanceFreq: rebalanceFreq,
	}

	if err := s.db.Create(position).Error; err != nil {
		return nil, err
	}

	return position, nil
}

// UpdatePosition 更新持仓
func (s *PortfolioService) UpdatePosition(positionID uint, weight float64, rebalanceFreq string) error {
	updates := map[string]interface{}{}

	// 权重验证 - 允许0值（表示不更新）和0-1之间的有效值
	if weight >= 0 && weight <= 1 {
		updates["weight"] = weight
	}

	if rebalanceFreq != "" {
		validFreqs := map[string]bool{
			"quarterly":  true,
			"semiannual": true,
			"annual":     true,
		}
		if validFreqs[rebalanceFreq] {
			updates["rebalance_freq"] = rebalanceFreq
		}
	}

	if len(updates) == 0 {
		return errors.New("没有有效的更新字段")
	}

	return s.db.Model(&models.Position{}).Where("id = ?", positionID).Updates(updates).Error
}

// RemovePosition 删除持仓
func (s *PortfolioService) RemovePosition(positionID uint) error {
	return s.db.Delete(&models.Position{}, positionID).Error
}

// GetPortfolioPositions 获取组合持仓详情
func (s *PortfolioService) GetPortfolioPositions(portfolioID uint) ([]models.Position, error) {
	var positions []models.Position
	if err := s.db.Where("portfolio_id = ?", portfolioID).Find(&positions).Error; err != nil {
		return nil, err
	}
	return positions, nil
}

// ValidatePortfolioWeights 验证组合权重是否合理
func (s *PortfolioService) ValidatePortfolioWeights(portfolioID uint) (bool, float64, error) {
	positions, err := s.GetPortfolioPositions(portfolioID)
	if err != nil {
		return false, 0, err
	}

	totalWeight := 0.0
	for _, position := range positions {
		totalWeight += position.Weight
	}

	// 权重总和应该接近1 (允许小的误差)
	isValid := totalWeight >= 0.99 && totalWeight <= 1.01
	return isValid, totalWeight, nil
}

// RebalancePortfolio 按照指定频率重新平衡组合
func (s *PortfolioService) RebalancePortfolio(portfolioID uint, rebalanceDate time.Time) error {
	positions, err := s.GetPortfolioPositions(portfolioID)
	if err != nil {
		return err
	}

	// 按照再平衡频率筛选需要调整的持仓
	var positionsToRebalance []models.Position
	for _, position := range positions {
		shouldRebalance := false

		switch position.RebalanceFreq {
		case "quarterly":
			// 检查是否是季度末
			shouldRebalance = isQuarterEnd(rebalanceDate)
		case "semiannual":
			// 检查是否是半年末
			shouldRebalance = isSemiannualEnd(rebalanceDate)
		case "annual":
			// 检查是否是年末
			shouldRebalance = isAnnualEnd(rebalanceDate)
		}

		if shouldRebalance {
			positionsToRebalance = append(positionsToRebalance, position)
		}
	}

	// 执行重新平衡逻辑
	// 这里可以根据实际需求实现具体的重新平衡策略
	// 例如：按目标权重重新分配资金

	return nil
}

// 辅助函数：判断是否季度末
func isQuarterEnd(date time.Time) bool {
	month := date.Month()
	day := date.Day()

	// 3月31日, 6月30日, 9月30日, 12月31日
	return (month == 3 && day == 31) ||
		(month == 6 && day == 30) ||
		(month == 9 && day == 30) ||
		(month == 12 && day == 31)
}

// 辅助函数：判断是否半年末
func isSemiannualEnd(date time.Time) bool {
	month := date.Month()
	day := date.Day()

	// 6月30日, 12月31日
	return (month == 6 && day == 30) ||
		(month == 12 && day == 31)
}

// 辅助函数：判断是否年末
func isAnnualEnd(date time.Time) bool {
	month := date.Month()
	day := date.Day()

	// 12月31日
	return month == 12 && day == 31
}

// ============ 资产配置相关方法 ============

// CreateAssetAllocation 创建资产配置
func (s *PortfolioService) CreateAssetAllocation(portfolioID uint, assetName string, assetWeight float64, strategy, rebalanceFreq string) (*models.AssetAllocation, error) {
	rebalanceFreqVal := rebalanceFreq
	if rebalanceFreqVal == "" {
		rebalanceFreqVal = "quarterly"
	}
	strategyVal := strategy
	if strategyVal == "" {
		strategyVal = "fixed"
	}

	asset := &models.AssetAllocation{
		PortfolioID:   portfolioID,
		AssetName:     assetName,
		AssetWeight:   assetWeight,
		Strategy:      strategyVal,
		RebalanceFreq: rebalanceFreqVal,
	}

	if err := s.db.Create(asset).Error; err != nil {
		return nil, err
	}

	return asset, nil
}

// UpdateAssetAllocation 更新资产配置
func (s *PortfolioService) UpdateAssetAllocation(assetID uint, assetName string, assetWeight float64, strategy, rebalanceFreq string) error {
	updates := map[string]interface{}{}
	if assetName != "" {
		updates["asset_name"] = assetName
	}
	if assetWeight > 0 {
		updates["asset_weight"] = assetWeight
	}
	if strategy != "" {
		updates["strategy"] = strategy
	}
	if rebalanceFreq != "" {
		updates["rebalance_freq"] = rebalanceFreq
	}

	if len(updates) == 0 {
		return nil
	}

	return s.db.Model(&models.AssetAllocation{}).Where("id = ?", assetID).Updates(updates).Error
}

// DeleteAssetAllocation 删除资产配置
func (s *PortfolioService) DeleteAssetAllocation(assetID uint) error {
	// 先删除该资产下的所有基金
	if err := s.db.Where("asset_id = ?", assetID).Delete(&models.AssetFund{}).Error; err != nil {
		return err
	}
	// 再删除资产配置
	return s.db.Delete(&models.AssetAllocation{}, assetID).Error
}

// AddFundToAsset 向资产添加基金
func (s *PortfolioService) AddFundToAsset(assetID uint, fundCode, fundName string, weight float64) (*models.AssetFund, error) {
	fund := &models.AssetFund{
		AssetID:  assetID,
		FundCode: fundCode,
		FundName: fundName,
		Weight:   weight,
	}

	if err := s.db.Create(fund).Error; err != nil {
		return nil, err
	}

	return fund, nil
}

// UpdateAssetFund 更新资产内的基金
func (s *PortfolioService) UpdateAssetFund(fundID uint, weight float64) error {
	return s.db.Model(&models.AssetFund{}).Where("id = ?", fundID).Update("weight", weight).Error
}

// DeleteAssetFund 删除资产内的基金
func (s *PortfolioService) DeleteAssetFund(fundID uint) error {
	return s.db.Delete(&models.AssetFund{}, fundID).Error
}

// GetAssetAllocations 获取组合的所有资产配置
func (s *PortfolioService) GetAssetAllocations(portfolioID uint) ([]models.AssetAllocation, error) {
	var assets []models.AssetAllocation
	err := s.db.Preload("Funds").Where("portfolio_id = ?", portfolioID).Find(&assets).Error
	return assets, err
}
