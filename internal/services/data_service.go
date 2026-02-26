package services

import (
	"aip-tools/internal/models"
	"aip-tools/pkg/fundapi"
	"gorm.io/gorm"
	"log"
	"time"
)

// DataService 数据服务
type DataService struct {
	db      *gorm.DB
	fundAPI *fundapi.FundAPIClient
}

// NewDataService 创建新的数据服务
func NewDataService(db *gorm.DB) *DataService {
	return &DataService{
		db:      db,
		fundAPI: fundapi.NewFundAPIClient(),
	}
}

// EnsureFundExists 确保基金存在，直接从API获取（不存储到数据库）
func (s *DataService) EnsureFundExists(fundCode string) (*models.Fund, error) {
	// 直接从API获取基金信息
	fundInfo, err := s.fundAPI.GetFundInfo(fundCode)
	if err != nil {
		return nil, err
	}

	// 转换为数据库模型格式
	fund := &models.Fund{
		Code:        fundInfo.Code,
		Name:        fundInfo.Name,
		Type:        fundInfo.Type,
		Company:     fundInfo.Company,
		Established: fundInfo.Established,
	}

	log.Printf("从API获取基金信息: %s - %s", fundCode, fundInfo.Name)
	return fund, nil
}

// GetFundNavData 获取基金净值数据（优先从数据库获取，没有则从API获取并存储全部数据）
func (s *DataService) GetFundNavData(fundCode string, startDate, endDate time.Time) ([]models.FundNav, error) {

	// 先从数据库查询指定时间范围的数据
	var fundNavs []models.FundNav
	result := s.db.Where("fund_code = ? AND date BETWEEN ? AND ?", fundCode, startDate, endDate).Find(&fundNavs)
	if result.Error != nil {
		log.Printf("查询数据库失败: %v", result.Error)
	} else if len(fundNavs) > 0 {
		log.Printf("从数据库获取基金%s的%d条净值数据", fundCode, len(fundNavs))
		return fundNavs, nil
	}

	// 数据库中没有数据，从API获取全部历史数据
	navData, err := s.fundAPI.GetFundNavHistory(fundCode)
	if err != nil {
		return nil, err
	}

	// 转换为数据库模型
	var allFundNavs []models.FundNav
	for _, nav := range navData {
		fundNav := models.FundNav{
			FundCode: fundCode,
			Date:     nav.Date,
			Nav:      nav.Nav,
			AccNav:   nav.AccNav,
		}
		allFundNavs = append(allFundNavs, fundNav)
	}

	// 批量插入到数据库（分批次）
	if len(allFundNavs) > 0 {
		log.Println("开始批量插入基金净值数据...")

		const batchSize = 500
		for i := 0; i < len(allFundNavs); i += batchSize {
			end := i + batchSize
			if end > len(allFundNavs) {
				end = len(allFundNavs)
			}
			batch := allFundNavs[i:end]

			if err := s.db.Create(&batch).Error; err != nil {
				log.Printf("插入基金净值数据失败: %v", err)
			} else {
				log.Printf("已插入 %d / %d 条净值数据", end, len(allFundNavs))
			}
		}

		log.Printf("成功存储基金%s的%d条完整净值数据到数据库", fundCode, len(allFundNavs))
	}

	// 从数据库中查询指定时间范围的数据
	var filteredFundNavs []models.FundNav
	s.db.Where("fund_code = ? AND date BETWEEN ? AND ?", fundCode, startDate, endDate).Find(&filteredFundNavs)

	log.Printf("从东方财富获取基金%s的%d条净值数据，存储了%d条完整数据到数据库", fundCode, len(filteredFundNavs), len(allFundNavs))
	return filteredFundNavs, nil
}

// GetFundList 获取基金列表（从数据库）
func (s *DataService) GetFundList() ([]models.Fund, error) {
	var funds []models.Fund
	result := s.db.Find(&funds)
	return funds, result.Error
}

// SearchFundsInDB 在数据库中搜索基金
func (s *DataService) SearchFundsInDB(keyword string) ([]models.Fund, error) {
	var funds []models.Fund
	keywordPattern := "%" + keyword + "%"
	result := s.db.Where("code LIKE ? OR name LIKE ?", keywordPattern, keywordPattern).Find(&funds)
	return funds, result.Error
}

// SearchFunds 直接从API搜索基金（不使用数据库）
func (s *DataService) SearchFunds(keyword string) ([]models.Fund, error) {
	// 直接从API获取数据
	apiFunds, err := s.fundAPI.SearchFunds(keyword)
	if err != nil {
		return nil, err
	}

	// 转换为数据库模型格式
	var funds []models.Fund
	for _, apiFund := range apiFunds {
		funds = append(funds, models.Fund{
			Code:        apiFund.Code,
			Name:        apiFund.Name,
			Type:        apiFund.Type,
			Company:     apiFund.Company,
			Established: apiFund.Established,
		})
	}

	return funds, nil
}
