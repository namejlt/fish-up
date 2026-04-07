package models

import (
	"database/sql"
	"testing"
	"time"
)

func TestStockModel(t *testing.T) {
	stock := Stock{
		ID:              1,
		Code:            "600028",
		Name:            "中国石化",
		Industry:        sql.NullString{String: "石油化工", Valid: true},
		MarketCap:       65 * 1e8,
		ControllerType:  "国资委",
		ControllerLevel: "国务院",
		MainBusiness:    "石油勘探开发、炼油化工",
		BusinessSummary: "中国石化是全球最大的石油化工企业之一",
		IsMilitary:      false,
		IsValid:         true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if stock.Code != "600028" {
		t.Errorf("expected code 600028, got %s", stock.Code)
	}

	if stock.MarketCap != 65*1e8 {
		t.Errorf("expected market cap %v, got %v", 65*1e8, stock.MarketCap)
	}

	if !stock.IsValid {
		t.Error("expected stock to be valid")
	}
}

func TestStockFinancialModel(t *testing.T) {
	now := time.Now()
	financial := StockFinancial{
		ID:          1,
		StockID:     1,
		ReportDate:  now,
		Revenue:     1000,
		Profit:      100,
		TotalAssets: 5000,
		TotalDebt:   2000,
		ROE:         0.15,
		GrossMargin: 0.30,
		NetMargin:   0.10,
		DebtRatio:   0.40,
	}

	if financial.Profit != 100 {
		t.Errorf("expected profit 100, got %v", financial.Profit)
	}

	if financial.ROE != 0.15 {
		t.Errorf("expected ROE 0.15, got %v", financial.ROE)
	}

	if financial.DebtRatio != 0.40 {
		t.Errorf("expected debt ratio 0.40, got %v", financial.DebtRatio)
	}
}

func TestStockPriceModel(t *testing.T) {
	now := time.Now()
	price := StockPrice{
		ID:         1,
		StockID:    1,
		TradeDate:  now,
		OpenPrice:  10.0,
		HighPrice:  10.5,
		LowPrice:   9.8,
		ClosePrice: 10.3,
		Volume:     1000000,
		Amount:     10300000,
	}

	if price.ClosePrice != 10.3 {
		t.Errorf("expected close price 10.3, got %v", price.ClosePrice)
	}

	if price.Volume != 1000000 {
		t.Errorf("expected volume 1000000, got %v", price.Volume)
	}
}

func TestScreenerCriteria(t *testing.T) {
	criteria := ScreenerCriteria{
		ControllerTypes:  []string{"国资委", "央企"},
		ControllerLevels: []string{"国务院"},
		MinMarketCap:     0,
		MaxMarketCap:     200 * 1e8,
		Industries:       []string{"石油化工"},
		IsMilitary:       nil,
		ListedAfter:      time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	if len(criteria.ControllerTypes) != 2 {
		t.Errorf("expected 2 controller types, got %d", len(criteria.ControllerTypes))
	}

	if criteria.MaxMarketCap != 200*1e8 {
		t.Errorf("expected max market cap %v, got %v", 200*1e8, criteria.MaxMarketCap)
	}
}

func TestAnalysisResult(t *testing.T) {
	result := AnalysisResult{
		Stock: &Stock{
			Code: "600028",
			Name: "中国石化",
		},
		Principles: []PrincipleResult{
			{
				PrincipleID:   1,
				PrincipleName: "国企央企控股",
				Passed:        true,
				Score:         100,
				Details:       "实际控制人: 国资委",
			},
			{
				PrincipleID:   7,
				PrincipleName: "市值要求",
				Passed:        true,
				Score:         80,
				Details:       "市值: 65亿",
			},
		},
		OverallScore:   90,
		Recommendation: "强烈推荐买入",
		RiskFactors:    []string{},
	}

	if result.OverallScore != 90 {
		t.Errorf("expected overall score 90, got %v", result.OverallScore)
	}

	if result.Recommendation != "强烈推荐买入" {
		t.Errorf("expected recommendation '强烈推荐买入', got %s", result.Recommendation)
	}

	if len(result.Principles) != 2 {
		t.Errorf("expected 2 principles, got %d", len(result.Principles))
	}
}

func TestPrincipleResult(t *testing.T) {
	pr := PrincipleResult{
		PrincipleID:   1,
		PrincipleName: "国企央企控股",
		Passed:        true,
		Score:         100,
		Details:       "实际控制人: 国资委",
	}

	if !pr.Passed {
		t.Error("expected principle to pass")
	}

	if pr.Score != 100 {
		t.Errorf("expected score 100, got %v", pr.Score)
	}
}
