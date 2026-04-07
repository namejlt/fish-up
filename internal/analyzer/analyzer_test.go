package analyzer

import (
	"stock-analyzer/internal/models"
	"testing"
	"time"
)

func TestAnalyzeStateOwned(t *testing.T) {
	analyzer := &Analyzer{}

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
			name: "央企",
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
		{
			name: "空类型",
			stock: &models.Stock{
				ControllerType:  "",
				ControllerLevel: "国务院",
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.analyzeStateOwned(tt.stock)
			if result.Passed != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result.Passed)
			}
		})
	}
}

func TestAnalyzeMarketCap(t *testing.T) {
	analyzer := &Analyzer{}

	tests := []struct {
		name           string
		marketCap      float64
		expectedPassed bool
		expectedScore  float64
	}{
		{
			name:           "小于50亿",
			marketCap:      30 * 1e8,
			expectedPassed: true,
			expectedScore:  100,
		},
		{
			name:           "50-100亿",
			marketCap:      80 * 1e8,
			expectedPassed: true,
			expectedScore:  80,
		},
		{
			name:           "100-200亿",
			marketCap:      150 * 1e8,
			expectedPassed: true,
			expectedScore:  60,
		},
		{
			name:           "超过200亿",
			marketCap:      250 * 1e8,
			expectedPassed: false,
			expectedScore:  20,
		},
		{
			name:           "零市值",
			marketCap:      0,
			expectedPassed: false,
			expectedScore:  100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stock := &models.Stock{MarketCap: tt.marketCap}
			result := analyzer.analyzeMarketCap(stock)

			if result.Passed != tt.expectedPassed {
				t.Errorf("expected Passed %v, got %v", tt.expectedPassed, result.Passed)
			}
			if result.Score != tt.expectedScore {
				t.Errorf("expected Score %v, got %v", tt.expectedScore, result.Score)
			}
		})
	}
}

func TestAnalyzePerformance(t *testing.T) {
	analyzer := &Analyzer{}

	tests := []struct {
		name       string
		stock      *models.Stock
		financials []models.StockFinancial
		wantPassed bool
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
			wantPassed: true,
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
			wantPassed: true,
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
			wantPassed: false,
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
			wantPassed: true,
		},
		{
			name:       "财务数据不足",
			stock:      &models.Stock{IsMilitary: false},
			financials: []models.StockFinancial{},
			wantPassed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.analyzePerformance(tt.stock, tt.financials)
			if result.Passed != tt.wantPassed {
				t.Errorf("expected Passed %v, got %v", tt.wantPassed, result.Passed)
			}
		})
	}
}

func TestCalculateOverallScore(t *testing.T) {
	analyzer := &Analyzer{}

	tests := []struct {
		name     string
		results  []models.PrincipleResult
		minScore float64
		maxScore float64
	}{
		{
			name: "全部满分",
			results: []models.PrincipleResult{
				{PrincipleID: Principle1_StateOwned, Score: 100},
				{PrincipleID: Principle2_Performance, Score: 100},
				{PrincipleID: Principle3_Military, Score: 100},
				{PrincipleID: Principle4_Focus, Score: 100},
				{PrincipleID: Principle5_Simple, Score: 100},
				{PrincipleID: Principle6_PricePosition, Score: 100},
				{PrincipleID: Principle7_MarketCap, Score: 100},
				{PrincipleID: Principle8_Advantage, Score: 100},
			},
			minScore: 99,
			maxScore: 101,
		},
		{
			name: "全部零分",
			results: []models.PrincipleResult{
				{PrincipleID: Principle1_StateOwned, Score: 0},
				{PrincipleID: Principle2_Performance, Score: 0},
				{PrincipleID: Principle3_Military, Score: 0},
				{PrincipleID: Principle4_Focus, Score: 0},
				{PrincipleID: Principle5_Simple, Score: 0},
				{PrincipleID: Principle6_PricePosition, Score: 0},
				{PrincipleID: Principle7_MarketCap, Score: 0},
				{PrincipleID: Principle8_Advantage, Score: 0},
			},
			minScore: -1,
			maxScore: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := analyzer.calculateOverallScore(tt.results)
			if score < tt.minScore || score > tt.maxScore {
				t.Errorf("expected score between %v and %v, got %v", tt.minScore, tt.maxScore, score)
			}
		})
	}
}

func TestGenerateRecommendation(t *testing.T) {
	analyzer := &Analyzer{}

	tests := []struct {
		name         string
		overallScore float64
		passedCount  int
		expectedRec  string
	}{
		{
			name:         "强烈推荐",
			overallScore: 85,
			passedCount:  7,
			expectedRec:  "强烈推荐买入",
		},
		{
			name:         "建议买入",
			overallScore: 65,
			passedCount:  6,
			expectedRec:  "建议买入",
		},
		{
			name:         "谨慎观望",
			overallScore: 45,
			passedCount:  4,
			expectedRec:  "谨慎观望",
		},
		{
			name:         "不推荐",
			overallScore: 30,
			passedCount:  2,
			expectedRec:  "不推荐",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := make([]models.PrincipleResult, tt.passedCount)
			for i := 0; i < tt.passedCount; i++ {
				results[i] = models.PrincipleResult{Passed: true}
			}
			rec := analyzer.generateRecommendation(results, tt.overallScore)
			if rec != tt.expectedRec {
				t.Errorf("expected %v, got %v", tt.expectedRec, rec)
			}
		})
	}
}

func TestMinFunction(t *testing.T) {
	if min(1, 2) != 1 {
		t.Errorf("min(1, 2) should be 1")
	}
	if min(5, 3) != 3 {
		t.Errorf("min(5, 3) should be 3")
	}
	if min(10, 10) != 10 {
		t.Errorf("min(10, 10) should be 10")
	}
}
