package aktools

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		baseURL: "http://192.168.68.100:8080",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func NewClientWithBaseURL(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type ETFNavData struct {
	Date     string  `json:"日期"`
	Open     float64 `json:"开盘"`
	Close    float64 `json:"收盘"`
	High     float64 `json:"最高"`
	Low      float64 `json:"最低"`
	Volume   int64   `json:"成交量"`
	Amount   float64 `json:"成交额"`
	Change   float64 `json:"涨跌幅"`
	Turnover float64 `json:"换手率"`
}

type IndexData struct {
	Date  string  `json:"date"`
	Open  float64 `json:"open"`
	Close float64 `json:"close"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
}

type FundInfo struct {
	Code        string `json:"基金代码"`
	Name        string `json:"基金名称"`
	FullName    string `json:"基金全称"`
	Company     string `json:"基金公司"`
	Manager     string `json:"基金经理"`
	Type        string `json:"基金类型"`
	Established string `json:"成立时间"`
	Scale       string `json:"最新规模"`
}

// GetETFNavHistory 获取ETF历史净值
func (c *Client) GetETFNavHistory(symbol string, startDate, endDate string) ([]ETFNavData, error) {
	url := fmt.Sprintf("%s/api/public/fund_etf_hist_em?symbol=%s", c.baseURL, symbol)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var data []ETFNavData
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	// 如果指定了日期范围，进行过滤
	if startDate != "" || endDate != "" {
		filtered := make([]ETFNavData, 0)
		for _, item := range data {
			if startDate != "" && item.Date < startDate {
				continue
			}
			if endDate != "" && item.Date > endDate {
				continue
			}
			filtered = append(filtered, item)
		}
		return filtered, nil
	}

	return data, nil
}

// GetFundInfo 获取基金基本信息
func (c *Client) GetFundInfo(symbol string) (*FundInfo, error) {
	url := fmt.Sprintf("%s/api/public/fund_individual_basic_info_xq?symbol=%s", c.baseURL, symbol)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 解析为 key-value 数组
	var kvData []struct {
		Item  string `json:"item"`
		Value string `json:"value"`
	}

	if err := json.Unmarshal(body, &kvData); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	// 转换为FundInfo结构
	info := &FundInfo{}
	for _, item := range kvData {
		switch item.Item {
		case "基金代码":
			info.Code = item.Value
		case "基金名称":
			info.Name = item.Value
		case "基金全称":
			info.FullName = item.Value
		case "基金公司":
			info.Company = item.Value
		case "基金经理":
			info.Manager = item.Value
		case "基金类型":
			info.Type = item.Value
		case "成立时间":
			info.Established = item.Value
		case "最新规模":
			info.Scale = item.Value
		}
	}

	return info, nil
}

// GetAllFunds 获取所有基金基本信息
func (c *Client) GetAllFunds() ([]map[string]interface{}, error) {
	url := fmt.Sprintf("%s/api/public/fund_name_em", c.baseURL)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var data []map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return data, nil
}

// GetFundNavHistory 获取基金历史净值
func (c *Client) GetFundNavHistory(fundCode string, startDate, endDate string) ([]ETFNavData, error) {
	startDate = strings.ReplaceAll(startDate, "-", "")
	endDate = strings.ReplaceAll(endDate, "-", "")

	url := fmt.Sprintf("%s/api/public/fund_etf_hist_em?symbol=%s&start_date=%s&end_date=%s", c.baseURL, fundCode, startDate, endDate)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var data []ETFNavData
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return data, nil
}

type FundNavInfo struct {
	Date        string  `json:"净值日期"`
	Nav         float64 `json:"单位净值"`
	DailyGrowth float64 `json:"日增长率"`
}

func (c *Client) GetFundOpenNavHistory(fundCode string) ([]FundNavInfo, error) {
	url := fmt.Sprintf("%s/api/public/fund_open_fund_info_em?symbol=%s", c.baseURL, fundCode)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var data []FundNavInfo
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return data, nil
}

type IndexHistData struct {
	Date      string  `json:"日期"`
	Open      float64 `json:"开盘"`
	Close     float64 `json:"收盘"`
	High      float64 `json:"最高"`
	Low       float64 `json:"最低"`
	Volume    int     `json:"成交量"`
	Amount    float64 `json:"成交额"`
	Amplitude float64 `json:"振幅"`
	Change    float64 `json:"涨跌幅"`
	ChangeAmt float64 `json:"涨跌额"`
	Turnover  float64 `json:"换手率"`
}

func (c *Client) GetIndexHistory(indexCode string, startDate, endDate string) ([]IndexHistData, error) {
	startDate = strings.ReplaceAll(startDate, "-", "")
	endDate = strings.ReplaceAll(endDate, "-", "")

	url := fmt.Sprintf("%s/api/public/index_zh_a_hist?symbol=%s&start_date=%s&end_date=%s", c.baseURL, indexCode, startDate, endDate)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var data []IndexHistData
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return data, nil
}
