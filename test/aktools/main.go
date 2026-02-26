package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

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

func main() {
	client := &http.Client{Timeout: 30 * time.Second}

	// 1. 测试获取ETF历史净值
	fmt.Println("=== 1. 测试获取ETF历史净值 ===")
	url := "http://localhost:8090/api/public/fund_etf_hist_em?symbol=510300"
	resp, err := client.Get(url)
	if err != nil {
		fmt.Printf("获取ETF历史净值失败: %v\n", err)
	} else {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var data []ETFNavData
		json.Unmarshal(body, &data)
		// 过滤日期范围
		filtered := make([]ETFNavData, 0)
		for _, item := range data {
			if item.Date >= "2024-01-01" && item.Date <= "2024-01-10" {
				filtered = append(filtered, item)
			}
		}
		fmt.Printf("成功获取 %d 条ETF净值数据\n", len(filtered))
		if len(filtered) > 0 {
			fmt.Printf("第一条: 日期=%s, 收盘价=%.4f\n", filtered[0].Date, filtered[0].Close)
			fmt.Printf("最后一条: 日期=%s, 收盘价=%.4f\n", filtered[len(filtered)-1].Date, filtered[len(filtered)-1].Close)
		}
	}

	// 2. 测试获取指数历史数据
	fmt.Println("\n=== 2. 测试获取指数历史数据 ===")
	url = "http://localhost:8090/api/public/stock_zh_index_daily?symbol=sh000300"
	resp2, err := client.Get(url)
	if err != nil {
		fmt.Printf("获取指数历史数据失败: %v\n", err)
	} else {
		defer resp2.Body.Close()
		body2, _ := io.ReadAll(resp2.Body)
		var data2 []IndexData
		json.Unmarshal(body2, &data2)
		// 过滤日期范围
		filtered2 := make([]IndexData, 0)
		for _, item := range data2 {
			dateStr := item.Date
			if len(dateStr) > 10 {
				dateStr = dateStr[:10]
			}
			if dateStr >= "2024-01-01" && dateStr <= "2024-01-10" {
				filtered2 = append(filtered2, item)
			}
		}
		fmt.Printf("成功获取 %d 条指数数据\n", len(filtered2))
		if len(filtered2) > 0 {
			fmt.Printf("第一条: 日期=%s, 收盘价=%.2f\n", filtered2[0].Date, filtered2[0].Close)
			fmt.Printf("最后一条: 日期=%s, 收盘价=%.2f\n", filtered2[len(filtered2)-1].Date, filtered2[len(filtered2)-1].Close)
		}
	}

	// 3. 测试获取基金基本信息
	fmt.Println("\n=== 3. 测试获取基金基本信息 ===")
	url = "http://localhost:8090/api/public/fund_individual_basic_info_xq?symbol=000001"
	resp3, err := client.Get(url)
	if err != nil {
		fmt.Printf("获取基金基本信息失败: %v\n", err)
	} else {
		defer resp3.Body.Close()
		body3, _ := io.ReadAll(resp3.Body)
		var kvData []struct {
			Item  string `json:"item"`
			Value string `json:"value"`
		}
		json.Unmarshal(body3, &kvData)
		for _, item := range kvData {
			switch item.Item {
			case "基金代码":
				fmt.Printf("基金代码: %s\n", item.Value)
			case "基金名称":
				fmt.Printf("基金名称: %s\n", item.Value)
			case "基金类型":
				fmt.Printf("基金类型: %s\n", item.Value)
			case "基金公司":
				fmt.Printf("基金公司: %s\n", item.Value)
			case "成立时间":
				fmt.Printf("成立时间: %s\n", item.Value)
			}
		}
	}

	// 4. 测试获取所有基金基本信息
	fmt.Println("\n=== 4. 测试获取所有基金基本信息 ===")
	url = "http://localhost:8090/api/public/fund_name_em"
	resp4, err := client.Get(url)
	if err != nil {
		fmt.Printf("获取所有基金基本信息失败: %v\n", err)
	} else {
		defer resp4.Body.Close()
		body4, _ := io.ReadAll(resp4.Body)
		var allFunds []map[string]interface{}
		json.Unmarshal(body4, &allFunds)
		fmt.Printf("成功获取 %d 只基金的基本信息\n", len(allFunds))
		if len(allFunds) > 0 {
			fmt.Printf("第一只基金: %v\n", allFunds[0])
		}
	}

	fmt.Println("\n所有测试完成!")
}
