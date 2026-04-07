package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"stock-analyzer/internal/database"
	"stock-analyzer/internal/models"
	"strings"
	"time"
)

type StockDataService struct {
	db     *database.DB
	client *http.Client
}

func NewStockDataService(db *database.DB) *StockDataService {
	return &StockDataService{
		db: db,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *StockDataService) FetchStockList() error {
	ctx := context.Background()

	url := "http://push2.eastmoney.com/api/qt/clist/get?cb=jQuery&pn=1&pz=5000&po=1&np=1&ut=bd1d9ddb04089700cf9c27f6f7426281&fltt=2&invt=2&fid=f3&fs=m:0+t:6,m:0+t:80,m:1+t:2,m:1+t:23,m:0+t:81+s:2048&fields=f12,f14,f2,f3,f4,f5,f6,f7,f8,f100"

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	bodyStr := string(body)
	startIdx := strings.Index(bodyStr, "(")
	endIdx := strings.LastIndex(bodyStr, ")")
	if startIdx != -1 && endIdx != -1 {
		bodyStr = bodyStr[startIdx+1 : endIdx]
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	data := result["data"].(map[string]interface{})
	diff := data["diff"].([]interface{})

	for _, item := range diff {
		stockData := item.(map[string]interface{})
		code := stockData["f12"].(string)
		name := stockData["f14"].(string)

		stock := &models.Stock{
			Code:    code,
			Name:    name,
			IsValid: true,
		}

		if industry, ok := stockData["f100"].(string); ok {
			stock.Industry = sql.NullString{String: industry, Valid: industry != ""}
		}

		if marketCap, ok := stockData["f9"].(float64); ok {
			stock.MarketCap = marketCap * 1e8
		}

		s.db.FirstOrCreateStock(stock)
	}

	return nil
}

func (s *StockDataService) FetchStockFinancials(code string, stockID int64) error {
	ctx := context.Background()

	url := fmt.Sprintf("http://push2his.eastmoney.com/api/qt/slist/get?secid=1.%s&fields=f1,f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f13", code)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (s *StockDataService) FetchStockPrices(code string, stockID int64, days int) error {
	ctx := context.Background()

	endDate := time.Now().Format("20060102")
	startDate := time.Now().AddDate(0, 0, -days).Format("20060102")

	url := fmt.Sprintf("http://push2his.eastmoney.com/api/qt/stock/kline/get?cb=jQuery&secid=1.%s&fields1=f1,f2,f3,f4,f5,f6&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61&klt=101&fqt=1&beg=%s&end=%s", code, startDate, endDate)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	bodyStr := string(body)
	startIdx := strings.Index(bodyStr, "(")
	endIdx := strings.LastIndex(bodyStr, ")")
	if startIdx != -1 && endIdx != -1 {
		bodyStr = bodyStr[startIdx+1 : endIdx]
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return err
	}

	data := result["data"].(map[string]interface{})
	klines := data["klist"].([]interface{})

	for _, kline := range klines {
		kl := kline.(map[string]interface{})

		tradeDate, _ := time.Parse("20060102", kl["f51"].(string))

		price := &models.StockPrice{
			StockID:    stockID,
			TradeDate:  tradeDate,
			OpenPrice:  toFloat64(kl["f52"]),
			HighPrice:  toFloat64(kl["f53"]),
			LowPrice:   toFloat64(kl["f54"]),
			ClosePrice: toFloat64(kl["f55"]),
			Volume:     toInt64(kl["f56"]),
			Amount:     toFloat64(kl["f57"]),
		}

		s.db.FirstOrCreatePrice(price)
	}

	return nil
}

func (s *StockDataService) UpdateStateOwnedStocks() error {
	stateOwnedCodes := []string{
		"600028", "600030", "600031", "600050", "600089",
		"600104", "600109", "600111", "600115", "600118",
		"600150", "600170", "600176", "600183", "600190",
		"600196", "600276", "600309", "600352", "600398",
		"600518", "600585", "600690", "600704", "600887",
		"601006", "601088", "601118", "601138", "601166",
		"601186", "601288", "601318", "601390", "601398",
		"601601", "601618", "601628", "601668", "601727",
		"601857", "601899", "603259", "603288", "603899",
	}

	for _, code := range stateOwnedCodes {
		stock, err := s.db.GetStockByCode(code)
		if err != nil {
			continue
		}

		stock.ControllerType = "国企"
		stock.ControllerLevel = "省级"

		if strings.HasPrefix(code, "60") {
			stock.ControllerLevel = "国务院"
		}

		s.db.UpdateStock(stock)
	}

	return nil
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		if val == "-" || val == "" {
			return 0
		}
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	}
	return 0
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case int:
		return int64(val)
	case int64:
		return val
	case string:
		if val == "-" || val == "" {
			return 0
		}
		var i int64
		fmt.Sscanf(val, "%d", &i)
		return i
	}
	return 0
}
