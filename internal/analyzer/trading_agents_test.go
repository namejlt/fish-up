package analyzer

import (
	"database/sql"
	"stock-analyzer/internal/models"
	"testing"
	"time"
)

func TestTradingAgentEquityCompliance(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name     string
		stock    *models.Stock
		expected bool
	}{
		{
			name: "国资委控股",
			stock: &models.Stock{
				ControllerType:  "国资委",
				ControllerLevel: "国务院",
			},
			expected: true,
		},
		{
			name: "央企省级",
			stock: &models.Stock{
				ControllerType:  "央企",
				ControllerLevel: "省级",
			},
			expected: true,
		},
		{
			name: "国企省级",
			stock: &models.Stock{
				ControllerType:  "国企",
				ControllerLevel: "省级",
			},
			expected: true,
		},
		{
			name: "民营",
			stock: &models.Stock{
				ControllerType:  "民营",
				ControllerLevel: "",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := agent.runEquityCompliance(nil, tt.stock)
			if result.Passed != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result.Passed)
			}
		})
	}
}

func TestTradingAgentMarketCap(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name        string
		marketCap   float64
		expectPass  bool
		expectScore float64
	}{
		{
			name:        "小于50亿",
			marketCap:   30 * 1e8,
			expectPass:  true,
			expectScore: 100,
		},
		{
			name:        "50-100亿",
			marketCap:   80 * 1e8,
			expectPass:  true,
			expectScore: 80,
		},
		{
			name:        "100-200亿",
			marketCap:   150 * 1e8,
			expectPass:  true,
			expectScore: 60,
		},
		{
			name:        "超过200亿",
			marketCap:   250 * 1e8,
			expectPass:  false,
			expectScore: 20,
		},
		{
			name:        "零市值",
			marketCap:   0,
			expectPass:  false,
			expectScore: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{MarketCap: tt.marketCap}
			result := agent.runMarketCapControl(nil, stock)
			if result.Passed != tt.expectPass {
				t.Errorf("expected Passed %v, got %v", tt.expectPass, result.Passed)
			}
			if result.Score != tt.expectScore {
				t.Errorf("expected Score %v, got %v", tt.expectScore, result.Score)
			}
		})
	}
}

func TestTradingAgentCyclePosition(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name     string
		industry string
		expected bool
	}{
		{
			name:     "石油化工-周期",
			industry: "石油化工",
			expected: true,
		},
		{
			name:     "煤炭-周期",
			industry: "煤炭",
			expected: true,
		},
		{
			name:     "有色金属-周期",
			industry: "有色金属",
			expected: true,
		},
		{
			name:     "军工-周期",
			industry: "军工",
			expected: true,
		},
		{
			name:     "医药-非周期",
			industry: "医药",
			expected: false,
		},
		{
			name:     "食品饮料-非周期",
			industry: "食品饮料",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{
				Industry: sql.NullString{String: tt.industry, Valid: true},
			}
			result := agent.runCyclePosition(nil, stock)
			if result.Passed != tt.expected {
				t.Errorf("expected %v for industry %s, got %v", tt.expected, tt.industry, result.Passed)
			}
		})
	}
}

func TestTradingAgentPerformanceAudit(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name       string
		stock      *models.Stock
		financials []models.StockFinancial
		wantPass   bool
	}{
		{
			name:  "四年增长超过10倍",
			stock: &models.Stock{IsMilitary: false},
			financials: []models.StockFinancial{
				{ReportDate: time.Now(), Profit: 1000},
				{ReportDate: time.Now().AddDate(-1, 0, 0), Profit: 800},
				{ReportDate: time.Now().AddDate(-2, 0, 0), Profit: 400},
				{ReportDate: time.Now().AddDate(-3, 0, 0), Profit: 100},
				{ReportDate: time.Now().AddDate(-4, 0, 0), Profit: 80},
			},
			wantPass: true,
		},
		{
			name:  "单年三倍增长",
			stock: &models.Stock{IsMilitary: false},
			financials: []models.StockFinancial{
				{ReportDate: time.Now(), Profit: 400},
				{ReportDate: time.Now().AddDate(-1, 0, 0), Profit: 100},
				{ReportDate: time.Now().AddDate(-2, 0, 0), Profit: 90},
				{ReportDate: time.Now().AddDate(-3, 0, 0), Profit: 80},
				{ReportDate: time.Now().AddDate(-4, 0, 0), Profit: 70},
			},
			wantPass: true,
		},
		{
			name:  "军工企业业绩盈利",
			stock: &models.Stock{IsMilitary: true},
			financials: []models.StockFinancial{
				{ReportDate: time.Now(), Profit: 100},
				{ReportDate: time.Now().AddDate(-1, 0, 0), Profit: 80},
				{ReportDate: time.Now().AddDate(-2, 0, 0), Profit: 60},
				{ReportDate: time.Now().AddDate(-3, 0, 0), Profit: 50},
			},
			wantPass: true,
		},
		{
			name:  "军工企业业绩亏损",
			stock: &models.Stock{IsMilitary: true},
			financials: []models.StockFinancial{
				{ReportDate: time.Now(), Profit: -100},
				{ReportDate: time.Now().AddDate(-1, 0, 0), Profit: 50},
				{ReportDate: time.Now().AddDate(-2, 0, 0), Profit: 60},
				{ReportDate: time.Now().AddDate(-3, 0, 0), Profit: 70},
			},
			wantPass: false,
		},
		{
			name:       "财务数据不足",
			stock:      &models.Stock{IsMilitary: false},
			financials: []models.StockFinancial{},
			wantPass:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := agent.runPerformanceAudit(nil, tt.stock, tt.financials)
			if result.Passed != tt.wantPass {
				t.Errorf("expected Passed %v, got %v", tt.wantPass, result.Passed)
			}
		})
	}
}

func TestTradingAgentTechnicalShape(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name     string
		prices   []models.StockPrice
		wantPass bool
	}{
		{
			name:     "数据不足",
			prices:   []models.StockPrice{},
			wantPass: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{}
			result := agent.runTechnicalShape(nil, stock, tt.prices)
			if result.Passed != tt.wantPass {
				t.Errorf("expected Passed %v, got %v", tt.wantPass, result.Passed)
			}
		})
	}
}

func generateLowPriceData() []models.StockPrice {
	var prices []models.StockPrice
	baseDate := time.Now()

	recentPrices := make([]models.StockPrice, 60)
	for i := 0; i < 60; i++ {
		tradeDate := baseDate.AddDate(0, 0, -(60 - i))
		price := 10.5
		recentPrices[i] = models.StockPrice{
			TradeDate:  tradeDate,
			OpenPrice:  price,
			HighPrice:  price + 0.1,
			LowPrice:   price - 0.1,
			ClosePrice: price,
		}
	}

	oldPrices := make([]models.StockPrice, 440)
	for i := 0; i < 440; i++ {
		tradeDate := baseDate.AddDate(0, 0, -(60 + i))
		price := 10.5
		oldPrices[i] = models.StockPrice{
			TradeDate:  tradeDate,
			OpenPrice:  price,
			HighPrice:  price + 0.1,
			LowPrice:   price - 0.1,
			ClosePrice: price,
		}
	}

	prices = append(oldPrices, recentPrices...)
	return prices
}

func TestTradingAgentTrader(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name           string
		results        []AgentResult
		expectSelected bool
	}{
		{
			name: "全部通过",
			results: []AgentResult{
				{Role: RoleEquityCompliance, Passed: true, Score: 100},
				{Role: RolePerformanceAudit, Passed: true, Score: 90},
				{Role: RoleBusinessPurity, Passed: true, Score: 80},
				{Role: RoleRarityBarrier, Passed: true, Score: 80},
				{Role: RoleTechnicalShape, Passed: true, Score: 70},
				{Role: RoleMarketCapControl, Passed: true, Score: 100},
				{Role: RoleCyclePosition, Passed: true, Score: 80},
			},
			expectSelected: true,
		},
		{
			name: "一项不通过",
			results: []AgentResult{
				{Role: RoleEquityCompliance, Passed: true, Score: 100},
				{Role: RolePerformanceAudit, Passed: false, Score: 30},
				{Role: RoleBusinessPurity, Passed: true, Score: 80},
				{Role: RoleRarityBarrier, Passed: true, Score: 80},
				{Role: RoleTechnicalShape, Passed: true, Score: 70},
				{Role: RoleMarketCapControl, Passed: true, Score: 100},
				{Role: RoleCyclePosition, Passed: true, Score: 80},
			},
			expectSelected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{}
			decision := agent.runTrader(nil, stock, tt.results)
			if decision.Selected != tt.expectSelected {
				t.Errorf("expected Selected %v, got %v", tt.expectSelected, decision.Selected)
			}
		})
	}
}

func TestTradingAgentRiskOfficer(t *testing.T) {
	agent := NewTradingAgent(nil)

	tests := []struct {
		name          string
		traderResult  *FinalDecision
		expectPosSize int
	}{
		{
			name: "高分入选",
			traderResult: &FinalDecision{
				Selected:     true,
				OverallScore: 85,
			},
			expectPosSize: 15,
		},
		{
			name: "中分入选",
			traderResult: &FinalDecision{
				Selected:     true,
				OverallScore: 65,
			},
			expectPosSize: 10,
		},
		{
			name: "低分入选",
			traderResult: &FinalDecision{
				Selected:     true,
				OverallScore: 55,
			},
			expectPosSize: 5,
		},
		{
			name: "未入选",
			traderResult: &FinalDecision{
				Selected:     false,
				OverallScore: 40,
			},
			expectPosSize: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{}
			results := []AgentResult{}
			assessment := agent.runRiskOfficer(nil, stock, results, tt.traderResult)
			if assessment.PositionSize != tt.expectPosSize {
				t.Errorf("expected PositionSize %d, got %d", tt.expectPosSize, assessment.PositionSize)
			}
		})
	}
}

func TestTradingAgentDebate(t *testing.T) {
	agent := NewTradingAgent(nil)

	results := []AgentResult{
		{Role: RoleEquityCompliance, Passed: true, Score: 100, Conclusion: "国资控股"},
		{Role: RolePerformanceAudit, Passed: true, Score: 90, Conclusion: "业绩增长5倍"},
		{Role: RoleBusinessPurity, Passed: true, Score: 80, Conclusion: "主业聚焦"},
		{Role: RoleRarityBarrier, Passed: false, Score: 40, Warning: "壁垒不足"},
		{Role: RoleTechnicalShape, Passed: true, Score: 70, Conclusion: "低位盘整"},
		{Role: RoleMarketCapControl, Passed: true, Score: 100, Conclusion: "小市值"},
		{Role: RoleCyclePosition, Passed: true, Score: 80, Conclusion: "周期底部"},
	}

	stock := &models.Stock{}
	debate := agent.runDebate(nil, stock, results)

	if len(debate.BullCase) == 0 {
		t.Error("expected bull cases, got none")
	}

	if len(debate.BearCase) == 0 {
		t.Error("expected bear cases, got none")
	}
}
