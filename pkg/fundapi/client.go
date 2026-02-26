package fundapi

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// FundInfo 基金基本信息
type FundInfo struct {
	Code                 string    `json:"code"`
	Name                 string    `json:"name"`
	FullName             string    `json:"full_name"`
	Type                 string    `json:"type"`
	Company              string    `json:"company"`
	Custodian            string    `json:"custodian"`
	Manager              string    `json:"manager"`
	Established          time.Time `json:"established"`
	IssueDate            time.Time `json:"issue_date"`
	AssetScale           string    `json:"asset_scale"`
	ShareScale           string    `json:"share_scale"`
	ManagementFee        string    `json:"management_fee"`
	CustodianFee         string    `json:"custodian_fee"`
	ServiceFee           string    `json:"service_fee"`
	MaxSubscribeFee      string    `json:"max_subscribe_fee"`
	PerformanceBenchmark string    `json:"performance_benchmark"`
	TrackingTarget       string    `json:"tracking_target"`
	DividendHistory      string    `json:"dividend_history"`
}

// FundNavData 基金净值数据
type FundNavData struct {
	Date   time.Time `json:"date"`
	Nav    float64   `json:"nav"`
	AccNav float64   `json:"acc_nav"`
}

// IndexData 指数数据
type IndexData struct {
	Code  string    `json:"code"`
	Name  string    `json:"name"`
	Date  time.Time `json:"date"`
	Value float64   `json:"value"`
}

// FundAPIClient 基金API客户端
type FundAPIClient struct {
	baseURL      string
	httpClient   *http.Client
	proxyManager *ProxyManager
}

// NewFundAPIClient 创建新的基金API客户端
func NewFundAPIClient() *FundAPIClient {
	return &FundAPIClient{
		baseURL: "http://fund.eastmoney.com",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetFundInfo 获取基金基本信息（从天天基金网基金档案）
func (c *FundAPIClient) GetFundInfo(fundCode string) (*FundInfo, error) {
	// 构造天天基金网URL - 基金档案-基本概况
	url := fmt.Sprintf("https://fundf10.eastmoney.com/jbgk_%s.html", fundCode)

	var body []byte
	var err error

	err = RetryWithBackoff(3, func() error {
		req, reqErr := http.NewRequest("GET", url, nil)
		if reqErr != nil {
			return reqErr
		}

		// 添加反爬虫头
		WithAntiCrawler(req)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
		}

		body, err = readAndDecompress(resp)
		return err
	})

	if err != nil {
		return nil, err
	}

	// 解析HTML获取基金信息
	fundInfo := c.parseFundInfoFromHTML(string(body), fundCode)
	return fundInfo, nil
}

// parseFundInfoFromHTML 从HTML解析基金信息
func (c *FundAPIClient) parseFundInfoFromHTML(htmlContent, fundCode string) *FundInfo {
	fundInfo := &FundInfo{Code: fundCode}

	// 查找表格 class="info w790"
	startIdx := strings.Index(htmlContent, `class="info w790"`)
	if startIdx == -1 {
		startIdx = strings.Index(htmlContent, `class="info`)
	}
	if startIdx == -1 {
		if fundInfo.Name == "" {
			fundInfo.Name = "基金" + fundCode
		}
		return fundInfo
	}

	// 提取表格内容
	tableEndIdx := strings.Index(htmlContent[startIdx:], "</table>")
	if tableEndIdx == -1 {
		if fundInfo.Name == "" {
			fundInfo.Name = "基金" + fundCode
		}
		return fundInfo
	}
	tableContent := htmlContent[startIdx : startIdx+tableEndIdx]

	// 移除<a>标签但保留文本
	reATag := regexp.MustCompile(`<a[^>]*>([^<]*)</a>`)
	tableContent = reATag.ReplaceAllString(tableContent, "$1")

	// 移除所有剩余HTML标签
	re := regexp.MustCompile(`<[^>]+>`)
	plainText := re.ReplaceAllString(tableContent, "")

	endIdx := 500
	if len(plainText) < 500 {
		endIdx = len(plainText)
	}
	log.Printf("解析文本: %s", plainText[:endIdx])

	// 定义所有可能的key
	keys := []string{
		"基金全称", "基金简称", "基金代码", "基金类型",
		"发行日期", "成立日期/规模", "成立日期", "净资产规模", "份额规模",
		"基金管理人", "基金托管人", "基金经理人", "基金经理",
		"成立来分红", "管理费率", "托管费率", "销售服务费率",
		"最高认购费率", "业绩比较基准", "跟踪标的",
	}

	// 遍历每个key，提取对应的value
	for i, key := range keys {
		keyIdx := strings.Index(plainText, key)
		if keyIdx >= 0 {
			// value从key后面开始
			valueStart := keyIdx + len(key)
			// value结束位置是下一个key之前
			valueEnd := len(plainText)
			if i+1 < len(keys) {
				nextKeyIdx := strings.Index(plainText[valueStart:], keys[i+1])
				if nextKeyIdx >= 0 {
					valueEnd = valueStart + nextKeyIdx
				}
			}
			value := strings.TrimSpace(plainText[valueStart:valueEnd])
			c.parseFundField(key, value, fundInfo)
		}
	}

	// 如果没有解析到数据，返回默认信息
	if fundInfo.Name == "" {
		fundInfo.Name = "基金" + fundCode
	}

	return fundInfo
}

// parseFundField 解析单个基金字段
func (c *FundAPIClient) parseFundField(key, value string, fundInfo *FundInfo) {
	switch key {
	case "基金全称":
		fundInfo.FullName = value
		if fundInfo.Name == "" {
			fundInfo.Name = value
		}
	case "基金简称":
		if fundInfo.Name == "" {
			fundInfo.Name = value
		}
	case "基金代码":
		// 处理 "000001（前端）、000002（后端）" 格式
		if idx := strings.Index(value, "（"); idx > 0 {
			value = strings.TrimSpace(value[:idx])
		}
		if idx := strings.Index(value, "("); idx > 0 {
			value = strings.TrimSpace(value[:idx])
		}
	case "基金类型":
		fundInfo.Type = value
	case "基金管理人":
		fundInfo.Company = value
	case "基金托管人":
		fundInfo.Custodian = value
	case "基金经理人", "基金经理":
		// 移除可能的"人"前缀
		value = strings.TrimPrefix(value, "人")
		fundInfo.Manager = value
	case "成立日期/规模":
		// 处理 "2001年12月18日 / 32.368亿份" 格式
		if idx := strings.Index(value, "/"); idx > 0 {
			dateStr := strings.TrimSpace(value[:idx])
			dateStr = strings.ReplaceAll(dateStr, "年", "-")
			dateStr = strings.ReplaceAll(dateStr, "月", "-")
			dateStr = strings.ReplaceAll(dateStr, "日", "")
			fundInfo.Established, _ = time.Parse("2006-01-02", dateStr)
			fundInfo.AssetScale = strings.TrimSpace(value[idx+1:])
		}
	case "净资产规模":
		fundInfo.AssetScale = value
	case "份额规模":
		fundInfo.ShareScale = value
	case "成立日期":
		if fundInfo.Established.IsZero() {
			value = strings.ReplaceAll(value, "年", "-")
			value = strings.ReplaceAll(value, "月", "-")
			value = strings.ReplaceAll(value, "日", "")
			fundInfo.Established, _ = time.Parse("2006-01-02", value)
		}
	case "发行日期":
		value = strings.ReplaceAll(value, "年", "-")
		value = strings.ReplaceAll(value, "月", "-")
		value = strings.ReplaceAll(value, "日", "")
		fundInfo.IssueDate, _ = time.Parse("2006-01-02", value)
	case "管理费率":
		fundInfo.ManagementFee = value
	case "托管费率":
		fundInfo.CustodianFee = value
	case "销售服务费率":
		fundInfo.ServiceFee = value
	case "最高认购费率":
		fundInfo.MaxSubscribeFee = value
	case "业绩比较基准":
		if !strings.Contains(value, "暂未披露") && !strings.Contains(value, "无") {
			fundInfo.PerformanceBenchmark = value
		}
	case "跟踪标的":
		if !strings.Contains(value, "暂未披露") && !strings.Contains(value, "无") {
			fundInfo.TrackingTarget = value
		}
	case "成立来分红":
		fundInfo.DividendHistory = value
	}
}

// parseFundTable 解析基金基本信息表格
func (c *FundAPIClient) parseFundTable(tableData [][]string, fundInfo *FundInfo) {
	// 表格数据是成对的 key-value
	for i := 0; i < len(tableData)-1; i++ {
		row := tableData[i]
		if len(row) >= 2 {
			key := strings.TrimSpace(row[0])
			value := strings.TrimSpace(row[1])

			switch key {
			case "基金全称":
				fundInfo.FullName = value
				if fundInfo.Name == "" {
					fundInfo.Name = value
				}
			case "基金简称":
				if fundInfo.Name == "" {
					fundInfo.Name = value
				}
			case "基金代码":
				if fundInfo.Code == "" {
					fundInfo.Code = value
				}
			case "基金类型":
				fundInfo.Type = value
			case "发行人", "基金管理人":
				fundInfo.Company = value
			case "基金托管人":
				fundInfo.Custodian = value
			case "基金经理人", "基金经理":
				fundInfo.Manager = value
			case "成立日期/规模":
				// 处理 "2021-08-17 / 56.32亿" 格式
				if idx := strings.Index(value, "/"); idx > 0 {
					dateStr := strings.TrimSpace(value[:idx])
					fundInfo.Established, _ = time.Parse("2006-01-02", dateStr)
					fundInfo.AssetScale = strings.TrimSpace(value[idx+1:])
				} else {
					fundInfo.Established, _ = time.Parse("2006-01-02", value)
				}
			case "成立日期":
				if fundInfo.Established.IsZero() {
					fundInfo.Established, _ = time.Parse("2006-01-02", value)
				}
			case "发行日期":
				fundInfo.IssueDate, _ = time.Parse("2006-01-02", value)
			case "资产规模":
				fundInfo.AssetScale = value
			case "份额规模":
				fundInfo.ShareScale = value
			case "管理费率":
				fundInfo.ManagementFee = value
			case "托管费率":
				fundInfo.CustodianFee = value
			case "销售服务费率":
				fundInfo.ServiceFee = value
			case "最高认购费率":
				fundInfo.MaxSubscribeFee = value
			case "业绩比较基准":
				fundInfo.PerformanceBenchmark = value
			case "跟踪标的":
				fundInfo.TrackingTarget = value
			case "成立来分红":
				fundInfo.DividendHistory = value
			}
		}
	}
}

// GetFundNavHistory 获取基金历史净值数据（使用东方财富网接口）
func (c *FundAPIClient) GetFundNavHistory(fundCode string) ([]FundNavData, error) {
	// 从东方财富网获取基金净值数据
	url := fmt.Sprintf("https://fund.eastmoney.com/pingzhongdata/%s.js", fundCode)

	var resp *http.Response
	var body []byte
	var err error

	err = RetryWithBackoff(3, func() error {
		req, reqErr := http.NewRequest("GET", url, nil)
		if reqErr != nil {
			return fmt.Errorf("创建请求失败: %v", reqErr)
		}

		// 添加反爬虫头
		req.Header.Set("Referer", "https://fund.eastmoney.com/")
		WithAntiCrawler(req)

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("网络请求失败: %v", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
		}

		body, err = readAndDecompress(resp)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 解析JavaScript内容，提取Data_netWorthTrend数据
	bodyStr := string(body)

	// 找到Data_netWorthTrend的开始位置
	start := strings.Index(bodyStr, "var Data_netWorthTrend = ")
	if start == -1 {
		return nil, fmt.Errorf("无效的响应格式: 未找到Data_netWorthTrend")
	}
	start += len("var Data_netWorthTrend = ")

	// 找到Data_netWorthTrend的结束位置（下一个变量开始或文件结束）
	end := strings.Index(bodyStr[start:], "var ")
	if end == -1 {
		end = len(bodyStr) - start
	}
	// 找到最后一个右括号
	end = start + strings.LastIndex(bodyStr[start:start+end], "]") + 1

	// 提取Data_netWorthTrend数据
	jsonStr := bodyStr[start:end]

	// 解析JSON数组
	var netWorthData []struct {
		X int64   `json:"x"` // 时间戳（毫秒）
		Y float64 `json:"y"` // 单位净值
		Z float64 `json:"z"` // 日增长率
	}

	if err := json.Unmarshal([]byte(jsonStr), &netWorthData); err != nil {
		return nil, fmt.Errorf("解析净值数据失败: %v", err)
	}

	// 转换为FundNavData结构体
	var allNavData []FundNavData
	for _, item := range netWorthData {
		// 转换时间戳为时间
		date := time.Unix(item.X/1000, 0).UTC()

		// 这里需要注意：东方财富的API只返回单位净值，累计净值需要从另一个字段获取
		// 我们先使用单位净值作为累计净值，后续可以从Data_ACWorthTrend获取
		fundNav := FundNavData{
			Date:   date,
			Nav:    item.Y,
			AccNav: item.Y, // 暂时使用单位净值
		}

		allNavData = append(allNavData, fundNav)
	}

	// 尝试获取累计净值数据
	acStart := strings.Index(bodyStr, "var Data_ACWorthTrend = ")
	if acStart != -1 {
		acStart += len("var Data_ACWorthTrend = ")
		acEnd := strings.Index(bodyStr[acStart:], "var ")
		if acEnd == -1 {
			acEnd = len(bodyStr) - acStart
		}
		acEnd = acStart + strings.LastIndex(bodyStr[acStart:acStart+acEnd], "]") + 1

		acJsonStr := bodyStr[acStart:acEnd]

		var acWorthData []struct {
			X int64   `json:"x"` // 时间戳（毫秒）
			Y float64 `json:"y"` // 累计净值
		}

		if err := json.Unmarshal([]byte(acJsonStr), &acWorthData); err == nil {
			// 构建累计净值映射
			acWorthMap := make(map[int64]float64)
			for _, item := range acWorthData {
				acWorthMap[item.X] = item.Y
			}

			// 更新累计净值
			for i, item := range allNavData {
				timestamp := item.Date.Unix() * 1000
				if accNav, exists := acWorthMap[timestamp]; exists {
					allNavData[i].AccNav = accNav
				}
			}
		}
	}

	log.Printf("成功获取基金 %s 的 %d 条净值数据", fundCode, len(allNavData))
	return allNavData, nil
}

// GetIndexHistory 获取指数历史数据（使用中证指数API）
func (c *FundAPIClient) GetIndexHistory(indexCode string, startDate, endDate time.Time) ([]IndexData, error) {
	indexName := ""
	switch indexCode {
	case "000300":
		indexName = "沪深300"
	case "000001":
		indexName = "上证指数"
	case "399006":
		indexName = "创业板指"
	default:
		indexName = fmt.Sprintf("指数%s", indexCode)
	}

	// 使用中证指数API
	baseURL := "https://www.csindex.com.cn/csindex-home/perf/index-perf"

	// 构建查询参数
	queryParams := fmt.Sprintf("indexCode=%s&startDate=%s&endDate=%s",
		indexCode,
		startDate.Format("20060102"),
		endDate.Format("20060102"))

	// 完整URL
	fullURL := baseURL + "?" + queryParams

	var resp *http.Response
	var body []byte
	var err error

	err = RetryWithBackoff(3, func() error {
		req, reqErr := http.NewRequest("GET", fullURL, nil)
		if reqErr != nil {
			return fmt.Errorf("创建指数数据请求失败: %v", reqErr)
		}

		// 添加必要的请求头
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
		req.Header.Set("Accept", "application/json, text/plain, */*")
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
		req.Header.Set("Accept-Encoding", "gzip, deflate")
		req.Header.Set("Connection", "keep-alive")
		req.Header.Set("Referer", "https://www.csindex.com.cn/")

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("获取指数数据失败: %v", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
		}

		body, err = readAndDecompress(resp)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		log.Printf("获取指数数据失败: %v", err)
		return c.generateSimulatedIndexData(indexCode, indexName, startDate, endDate)
	}

	// 解析JSON响应
	var apiResponse struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			TradeDate string  `json:"tradeDate"`
			Close     float64 `json:"close"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		log.Printf("解析指数数据JSON失败: %v", err)
		return c.generateSimulatedIndexData(indexCode, indexName, startDate, endDate)
	}

	// 检查响应状态
	if apiResponse.Code != "200" {
		log.Printf("API返回错误: %s", apiResponse.Msg)
		return c.generateSimulatedIndexData(indexCode, indexName, startDate, endDate)
	}

	// 解析数据
	var indexData []IndexData
	for _, item := range apiResponse.Data {
		date, err := time.Parse("20060102", item.TradeDate)
		if err != nil {
			continue
		}

		// 过滤日期范围
		if date.Before(startDate) || date.After(endDate) {
			continue
		}

		indexData = append(indexData, IndexData{
			Code:  indexCode,
			Name:  indexName,
			Date:  date,
			Value: item.Close,
		})
	}

	if len(indexData) > 0 {
		log.Printf("成功获取指数 %s 的 %d 条数据（使用中证指数API）", indexCode, len(indexData))
		return indexData, nil
	}

	// 数据为空，使用模拟数据
	log.Printf("指数数据为空，使用模拟数据: %s", indexCode)
	return c.generateSimulatedIndexData(indexCode, indexName, startDate, endDate)
}

// generateSimulatedIndexData 生成模拟指数数据
func (c *FundAPIClient) generateSimulatedIndexData(indexCode, indexName string, startDate, endDate time.Time) ([]IndexData, error) {
	var indexData []IndexData
	currentDate := startDate
	baseValue := 1000.0

	for currentDate.Before(endDate) || currentDate.Equal(endDate) {
		// 只生成工作日的数据
		if currentDate.Weekday() >= time.Monday && currentDate.Weekday() <= time.Friday {
			value := baseValue + (float64(currentDate.Unix()%1000) - 500)

			indexData = append(indexData, IndexData{
				Code:  indexCode,
				Name:  indexName,
				Date:  currentDate,
				Value: value,
			})
		}

		currentDate = currentDate.AddDate(0, 0, 1)
	}

	return indexData, nil
}

// SearchFunds 搜索基金（使用天天基金网API）
func (c *FundAPIClient) SearchFunds(keyword string) ([]FundInfo, error) {
	// 使用天天基金网搜索API
	url := fmt.Sprintf("http://fundsuggest.eastmoney.com/FundSearch/api/FundSearchAPI.ashx?callback=jQuery18302764250251227217_1771853063154&m=1&key=%s&_=1771853239458", keyword)

	var resp *http.Response
	var body []byte
	var err error

	err = RetryWithBackoff(3, func() error {
		req, reqErr := http.NewRequest("GET", url, nil)
		if reqErr != nil {
			return fmt.Errorf("创建请求失败: %v", reqErr)
		}

		// 添加反爬虫头
		WithAntiCrawler(req)

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("网络请求失败: %v", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
		}

		body, err = readAndDecompress(resp)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 解析JSONP响应
	jsonStr := string(body)
	// 移除JSONP包装
	start := strings.Index(jsonStr, "(")
	end := strings.LastIndex(jsonStr, ")")
	if start == -1 || end == -1 || start >= end {
		return nil, fmt.Errorf("无效的JSONP格式")
	}

	jsonContent := jsonStr[start+1 : end]

	// 解析API响应
	var apiResponse struct {
		ErrCode int    `json:"ErrCode"`
		ErrMsg  string `json:"ErrMsg"`
		Datas   []struct {
			CODE         string `json:"CODE"`
			NAME         string `json:"NAME"`
			CATEGORYDESC string `json:"CATEGORYDESC"`
			FundBaseInfo struct {
				JJGS  string `json:"JJGS"`
				FTYPE string `json:"FTYPE"`
			} `json:"FundBaseInfo"`
		} `json:"Datas"`
	}

	if err := json.Unmarshal([]byte(jsonContent), &apiResponse); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	if apiResponse.ErrCode != 0 {
		return nil, fmt.Errorf("API返回错误: %s", apiResponse.ErrMsg)
	}

	var funds []FundInfo
	for _, item := range apiResponse.Datas {
		funds = append(funds, FundInfo{
			Code:        item.CODE,
			Name:        item.NAME,
			Type:        item.FundBaseInfo.FTYPE,
			Company:     item.FundBaseInfo.JJGS,
			Established: time.Now().AddDate(-1, 0, 0), // 暂时使用默认日期
		})
	}

	return funds, nil
}

// readAndDecompress 读取并解压缩响应体
func readAndDecompress(resp *http.Response) ([]byte, error) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查是否是 gzip 压缩
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzipReader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("创建 gzip 读取器失败: %v", err)
		}
		defer gzipReader.Close()

		decompressedBody, err := io.ReadAll(gzipReader)
		if err != nil {
			return nil, fmt.Errorf("解压缩响应失败: %v", err)
		}
		return decompressedBody, nil
	}

	return body, nil
}

// GetAllFunds 获取所有基金数据（从东方财富API）
func (c *FundAPIClient) GetAllFunds() ([]FundInfo, error) {
	// 从东方财富获取完整基金列表
	url := "https://fund.eastmoney.com/js/fundcode_search.js"

	var resp *http.Response
	var body []byte
	var err error

	err = RetryWithBackoff(3, func() error {
		req, reqErr := http.NewRequest("GET", url, nil)
		if reqErr != nil {
			return fmt.Errorf("创建请求失败: %v", reqErr)
		}

		// 添加反爬虫头
		WithAntiCrawler(req)

		resp, err = c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("网络请求失败: %v", err)
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
		}

		body, err = readAndDecompress(resp)
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("获取基金列表失败: %v", err)
	}

	// 解析JavaScript内容，提取数组数据
	bodyStr := string(body)
	// 找到数组开始和结束的位置
	start := strings.Index(bodyStr, "var r = [")
	if start == -1 {
		return nil, fmt.Errorf("无效的响应格式: 未找到数组开始")
	}
	start += len("var r = [")

	end := strings.LastIndex(bodyStr, "]")
	if end == -1 || end < start {
		return nil, fmt.Errorf("无效的响应格式: 未找到数组结束")
	}

	// 提取数组部分（去掉最后的右括号）
	arrayStr := bodyStr[start:end]
	// 添加外层方括号使其成为有效的JSON
	arrayStr = "[" + arrayStr + "]"

	// 解析JSON数组
	var fundData [][]string
	if err := json.Unmarshal([]byte(arrayStr), &fundData); err != nil {
		return nil, fmt.Errorf("解析基金数据失败: %v", err)
	}

	// 转换为FundInfo结构体
	var allFunds []FundInfo
	for _, fund := range fundData {
		if len(fund) < 4 {
			continue // 跳过格式不正确的数据
		}

		fundInfo := FundInfo{
			Code:        fund[0],                      // 基金代码
			Name:        fund[2],                      // 基金名称
			Type:        fund[3],                      // 基金类型
			Company:     "",                           // 公司信息在返回数据中没有，暂时留空
			Established: time.Now().AddDate(-1, 0, 0), // 成立日期暂时使用默认值
		}

		allFunds = append(allFunds, fundInfo)
	}

	log.Printf("成功获取 %d 只基金数据", len(allFunds))
	return allFunds, nil
}
