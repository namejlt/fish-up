package analyzer

import (
	"context"
	"encoding/json"
	"fmt"
	"stock-analyzer/internal/database"
	"stock-analyzer/internal/llm"
	"stock-analyzer/internal/models"
	"time"
)

const (
	Principle1_StateOwned    = 1
	Principle2_Performance   = 2
	Principle3_Military      = 3
	Principle4_Focus         = 4
	Principle5_Simple        = 5
	Principle6_PricePosition = 6
	Principle7_MarketCap     = 7
	Principle8_Advantage     = 8
)

type Analyzer struct {
	db           *database.DB
	llmMgr       *llm.LLMManager
	tradingAgent *TradingAgent
}

func NewAnalyzer(db *database.DB, llmMgr *llm.LLMManager) *Analyzer {
	return &Analyzer{
		db:           db,
		llmMgr:       llmMgr,
		tradingAgent: NewTradingAgent(nil),
	}
}

func (a *Analyzer) AnalyzeStock(code string) (*models.AnalysisResult, error) {
	stock, err := a.db.GetStockByCode(code)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock: %w", err)
	}

	financials, err := a.db.GetStockFinancials(stock.ID, 5)
	if err != nil {
		return nil, fmt.Errorf("failed to get financials: %w", err)
	}

	prices, err := a.db.GetStockPrices(stock.ID, 730)
	if err != nil {
		return nil, fmt.Errorf("failed to get prices: %w", err)
	}

	results := make([]models.PrincipleResult, 0)

	results = append(results, a.analyzeStateOwned(stock))
	results = append(results, a.analyzePerformance(stock, financials))
	results = append(results, a.analyzeMilitary(stock, financials))
	results = append(results, a.analyzeFocus(stock))
	results = append(results, a.analyzeSimple(stock))
	results = append(results, a.analyzePricePosition(prices))
	results = append(results, a.analyzeMarketCap(stock))
	results = append(results, a.analyzeAdvantage(stock))

	overallScore := a.calculateOverallScore(results)
	recommendation := a.generateRecommendation(results, overallScore)
	riskFactors := a.identifyRiskFactors(results)

	return &models.AnalysisResult{
		Stock:          stock,
		Principles:     results,
		OverallScore:   overallScore,
		Recommendation: recommendation,
		RiskFactors:    riskFactors,
	}, nil
}

func (a *Analyzer) AnalyzeStockWithTradingAgents(ctx context.Context, code string) (*AgentReport, error) {
	stock, err := a.db.GetStockByCode(code)
	if err != nil {
		return nil, fmt.Errorf("failed to get stock: %w", err)
	}

	financials, err := a.db.GetStockFinancials(stock.ID, 5)
	if err != nil {
		financials = []models.StockFinancial{}
	}

	prices, err := a.db.GetStockPrices(stock.ID, 730)
	if err != nil {
		prices = []models.StockPrice{}
	}

	return a.tradingAgent.RunFullAnalysis(ctx, stock, financials, prices)
}

func (a *Analyzer) analyzeStateOwned(stock *models.Stock) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle1_StateOwned,
		PrincipleName: "国企央企控股",
	}

	isStateOwned := stock.ControllerType == "国资委" ||
		stock.ControllerType == "央企" ||
		stock.ControllerType == "国企"

	isProperLevel := stock.ControllerLevel == "国务院" ||
		stock.ControllerLevel == "省级"

	result.Passed = isStateOwned && isProperLevel
	result.Score = 0
	if result.Passed {
		result.Score = 100
		result.Details = fmt.Sprintf("实际控制人: %s, 控股层级: %s", stock.ControllerType, stock.ControllerLevel)
	} else {
		result.Details = "不符合国企央企要求"
	}

	return result
}

func (a *Analyzer) analyzePerformance(stock *models.Stock, financials []models.StockFinancial) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle2_Performance,
		PrincipleName: "业绩增长要求",
	}

	if len(financials) < 4 {
		result.Passed = false
		result.Score = 0
		result.Details = "财务数据不足，无法判断业绩增长"
		return result
	}

	if stock.IsMilitary {
		result.Passed = financials[0].Profit > 0
		result.Score = 50
		if result.Passed {
			result.Details = "军工企业，业绩不亏损，符合要求"
		} else {
			result.Details = "军工企业业绩亏损，不符合要求"
		}
		return result
	}

	latestProfit := financials[0].Profit
	fourYearsAgoProfit := financials[3].Profit

	profitGrowth := 0.0
	if fourYearsAgoProfit > 0 {
		profitGrowth = (latestProfit - fourYearsAgoProfit) / fourYearsAgoProfit
	}

	singleYearGrowth := 0.0
	if len(financials) >= 2 && financials[1].Profit > 0 {
		singleYearGrowth = (financials[0].Profit - financials[1].Profit) / financials[1].Profit
	}

	passed := profitGrowth >= 5.0 || profitGrowth >= 10.0 || singleYearGrowth >= 3.0

	result.Passed = passed
	if profitGrowth >= 10.0 {
		result.Score = 100
	} else if profitGrowth >= 5.0 {
		result.Score = 80
	} else if singleYearGrowth >= 3.0 {
		result.Score = 90
	} else {
		result.Score = 20
	}

	result.Details = fmt.Sprintf("四年利润增长: %.2f%%, 单年增长: %.2f%%", profitGrowth*100, singleYearGrowth*100)

	return result
}

func (a *Analyzer) analyzeMilitary(stock *models.Stock, financials []models.StockFinancial) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle3_Military,
		PrincipleName: "军工企业特殊标准",
	}

	if !stock.IsMilitary {
		result.Passed = true
		result.Score = 100
		result.Details = "非军工企业，不适用此原则"
		return result
	}

	if len(financials) == 0 {
		result.Passed = false
		result.Score = 0
		result.Details = "军工企业需要业绩数据"
		return result
	}

	notLoss := financials[0].Profit > 0

	result.Passed = notLoss
	if notLoss {
		result.Score = 100
		result.Details = "军工企业，业绩不亏损"
	} else {
		result.Score = 0
		result.Details = "军工企业业绩亏损"
	}

	return result
}

func (a *Analyzer) analyzeFocus(stock *models.Stock) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle4_Focus,
		PrincipleName: "主营集中度",
	}

	result.Passed = stock.MainBusiness != ""
	result.Score = 50
	if stock.MainBusiness != "" {
		result.Score = 100
		result.Details = fmt.Sprintf("主营业务: %s", stock.MainBusiness)
	} else {
		result.Details = "主营业务信息不明确"
	}

	return result
}

func (a *Analyzer) analyzeSimple(stock *models.Stock) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle5_Simple,
		PrincipleName: "业务模式简单",
	}

	result.Passed = stock.BusinessSummary != ""
	result.Score = 50
	if stock.BusinessSummary != "" && len(stock.BusinessSummary) > 20 {
		result.Score = 100
		result.Details = "业务模式可理解"
	} else {
		result.Details = "业务模式信息不完整"
	}

	return result
}

func (a *Analyzer) analyzePricePosition(prices []models.StockPrice) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle6_PricePosition,
		PrincipleName: "低价低位",
	}

	if len(prices) < 100 {
		result.Passed = false
		result.Score = 30
		result.Details = "K线数据不足，无法判断位置"
		return result
	}

	recentPrices := prices[len(prices)-60:]
	maxPrice := recentPrices[0].HighPrice
	minPrice := recentPrices[0].LowPrice
	currentPrice := recentPrices[len(recentPrices)-1].ClosePrice

	for _, p := range recentPrices {
		if p.HighPrice > maxPrice {
			maxPrice = p.HighPrice
		}
		if p.LowPrice < minPrice {
			minPrice = p.LowPrice
		}
	}

	positionRatio := (currentPrice - minPrice) / (maxPrice - minPrice)

	twoYearsData := len(prices) >= 480
	consolidation := false
	if twoYearsData {
		year1Prices := prices[len(prices)-480 : len(prices)-240]
		year2Prices := prices[len(prices)-240:]
		avg1 := a.calculateAverage(year1Prices)
		avg2 := a.calculateAverage(year2Prices)
		volatility := (avg2 - avg1) / avg1
		consolidation = volatility < 0.2
	}

	result.Passed = positionRatio < 0.5 && consolidation
	result.Score = positionRatio * 100
	if consolidation {
		result.Score += 20
	}
	if result.Score > 100 {
		result.Score = 100
	}

	result.Details = fmt.Sprintf("当前价格位置: %.2f%%, 两年盘整: %v", positionRatio*100, consolidation)

	return result
}

func (a *Analyzer) calculateAverage(prices []models.StockPrice) float64 {
	if len(prices) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range prices {
		sum += p.ClosePrice
	}
	return sum / float64(len(prices))
}

func (a *Analyzer) analyzeMarketCap(stock *models.Stock) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle7_MarketCap,
		PrincipleName: "市值要求",
	}

	maxMarketCap := 200.0 * 1e8
	passed := stock.MarketCap > 0 && stock.MarketCap <= maxMarketCap

	result.Passed = passed
	if stock.MarketCap <= 50*1e8 {
		result.Score = 100
	} else if stock.MarketCap <= 100*1e8 {
		result.Score = 80
	} else if stock.MarketCap <= 200*1e8 {
		result.Score = 60
	} else {
		result.Score = 20
	}

	result.Details = fmt.Sprintf("市值: %.2f亿元 (要求 <= 200亿)", stock.MarketCap/1e8)

	return result
}

func (a *Analyzer) analyzeAdvantage(stock *models.Stock) models.PrincipleResult {
	result := models.PrincipleResult{
		PrincipleID:   Principle8_Advantage,
		PrincipleName: "行业独特优势",
	}

	result.Passed = stock.Industry.Valid && stock.Industry.String != ""
	result.Score = 50
	if stock.Industry.Valid && stock.Industry.String != "" {
		result.Score = 80
		result.Details = fmt.Sprintf("所属行业: %s", stock.Industry.String)
	} else {
		result.Details = "行业信息不明确"
	}

	return result
}

func (a *Analyzer) calculateOverallScore(results []models.PrincipleResult) float64 {
	weights := map[int]float64{
		Principle1_StateOwned:    20,
		Principle2_Performance:   25,
		Principle3_Military:      10,
		Principle4_Focus:         10,
		Principle5_Simple:        5,
		Principle6_PricePosition: 10,
		Principle7_MarketCap:     10,
		Principle8_Advantage:     10,
	}

	var totalScore float64
	var totalWeight float64

	for _, r := range results {
		weight := weights[r.PrincipleID]
		totalScore += r.Score * weight
		totalWeight += weight
	}

	return totalScore / totalWeight
}

func (a *Analyzer) generateRecommendation(results []models.PrincipleResult, overallScore float64) string {
	passedCount := 0
	for _, r := range results {
		if r.Passed {
			passedCount++
		}
	}

	if overallScore >= 80 && passedCount >= 6 {
		return "强烈推荐买入"
	} else if overallScore >= 60 && passedCount >= 5 {
		return "建议买入"
	} else if overallScore >= 40 {
		return "谨慎观望"
	}
	return "不推荐"
}

func (a *Analyzer) identifyRiskFactors(results []models.PrincipleResult) []string {
	var risks []string
	for _, r := range results {
		if !r.Passed && r.PrincipleID != Principle3_Military {
			risks = append(risks, fmt.Sprintf("%s: %s", r.PrincipleName, r.Details))
		}
	}
	return risks
}

func (a *Analyzer) GenerateReport(code string, analysis *models.AnalysisResult) (*models.Report, error) {
	stock := analysis.Stock

	principlesJSON, _ := json.Marshal(analysis.Principles)
	scoreJSON, _ := json.Marshal(map[string]interface{}{
		"overall": analysis.OverallScore,
	})

	report := &models.Report{
		StockID:    stock.ID,
		Title:      fmt.Sprintf("%s 分析报告 - %s", stock.Name, time.Now().Format("2006-01-02")),
		Content:    analysis.Recommendation,
		Summary:    fmt.Sprintf("综合评分: %.2f, 推荐: %s", analysis.OverallScore, analysis.Recommendation),
		ReportType: "system",
		Principles: string(principlesJSON),
		Score:      string(scoreJSON),
		CreatedAt:  time.Now(),
	}

	if err := a.db.CreateReport(report); err != nil {
		return nil, err
	}

	return report, nil
}

func (a *Analyzer) ChatWithStock(ctx context.Context, stockCode, userQuestion string) (string, error) {
	stock, err := a.db.GetStockByCode(stockCode)
	if err != nil {
		return "", fmt.Errorf("failed to get stock: %w", err)
	}

	financials, _ := a.db.GetStockFinancials(stock.ID, 4)

	prompt := a.buildAnalysisPrompt(stock, financials, userQuestion)

	messages := []llm.Message{
		{Role: "user", Content: prompt},
	}

	response, err := a.llmMgr.Chat(ctx, messages)
	if err != nil {
		return "", err
	}

	query := &models.UserQuery{
		StockID:   stock.ID,
		QueryText: userQuestion,
	}
	a.db.CreateUserQuery(query)

	return response, nil
}

func (a *Analyzer) buildAnalysisPrompt(stock *models.Stock, financials []models.StockFinancial, question string) string {
	financialsJSON := ""
	if len(financials) > 0 {
		data, _ := json.Marshal(financials[:min(4, len(financials))])
		financialsJSON = string(data)
	}

	industry := ""
	if stock.Industry.Valid {
		industry = stock.Industry.String
	}

	prompt := fmt.Sprintf(`请分析以下股票并回答用户问题：

股票信息：
- 代码: %s
- 名称: %s
- 行业: %s
- 市值: %.2f亿元
- 实际控制人: %s (%s)
- 主营业务: %s
- 业务概要: %s

最近四年财务数据：
%s

用户问题：%s

请基于以下选股原则进行分析：
1. 国务院国资委控股的央企或省国资委控股的国企
2. 业绩四年内（军工除外）爆发式增长5-10倍，或单年三倍以上增长
3. 军工企业产品或服务国内独一无二、不可替代，业绩不亏损
4. 主营占比集中，专注于一个领域
5. 业务模式简单、可理解
6. 低价低位，两年以上盘整
7. 市值尽量小于200亿元
8. 行业内有独特优势

请给出专业分析。`, stock.Code, stock.Name, industry,
		stock.MarketCap/1e8, stock.ControllerType, stock.ControllerLevel,
		stock.MainBusiness, stock.BusinessSummary,
		financialsJSON, question)

	return prompt
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
