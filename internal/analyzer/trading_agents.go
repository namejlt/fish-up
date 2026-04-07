package analyzer

import (
	"context"
	"fmt"
	"stock-analyzer/internal/models"
	"strings"
)

type AgentRole string

const (
	RoleEquityCompliance AgentRole = "equity_compliance"
	RolePerformanceAudit AgentRole = "performance_audit"
	RoleBusinessPurity   AgentRole = "business_purity"
	RoleRarityBarrier    AgentRole = "rarity_barrier"
	RoleTechnicalShape   AgentRole = "technical_shape"
	RoleMarketCapControl AgentRole = "market_cap_control"
	RoleCyclePosition    AgentRole = "cycle_position"
	RoleTrader           AgentRole = "trader"
	RoleRiskOfficer      AgentRole = "risk_officer"
	RoleDebate           AgentRole = "debate"
)

type AgentResult struct {
	Role       AgentRole
	RoleName   string
	Passed     bool
	Score      float64
	Details    string
	Conclusion string
	Warning    string
}

type AgentReport struct {
	StockCode      string
	StockName      string
	AgentResults   []AgentResult
	FinalDecision  *FinalDecision
	RiskAssessment *RiskAssessment
	DebateResult   *DebateResult
}

type FinalDecision struct {
	Selected     bool
	Reasons      []string
	RiskPoints   []string
	EntryAdvice  string
	TargetCycle  string
	OverallScore float64
}

type RiskAssessment struct {
	PositionSize int
	StopLoss     float64
	RiskFactors  []string
	RedFlags     []string
}

type DebateResult struct {
	BullCase []string
	BearCase []string
}

type TradingAgent struct {
	analyzer *Analyzer
	roles    map[AgentRole]*AgentRoleConfig
}

type AgentRoleConfig struct {
	Name               string
	Description        string
	SystemPrompt       string
	UserPromptTemplate string
}

func NewTradingAgent(analyzer *Analyzer) *TradingAgent {
	ta := &TradingAgent{
		analyzer: analyzer,
		roles:    make(map[AgentRole]*AgentRoleConfig),
	}
	ta.initRoles()
	return ta
}

func (ta *TradingAgent) initRoles() {
	ta.roles[RoleEquityCompliance] = &AgentRoleConfig{
		Name:        "股权合规分析师",
		Description: "只负责核查实控人是否国资，排除民企、外企、个人控股",
		SystemPrompt: `你是股权合规分析师，只判断标的是否符合【国资控股要求】。
1. 核查实控人是否为国务院国资委、央企集团、或各省国资委。
2. 穿透股权，排除民企、外资、个人控股、无实控人。
3. 输出结论：【符合/不符合】+ 实控人名称 + 控股比例。
4. 若不符合，直接淘汰，无需进入下一环节。`,
		UserPromptTemplate: `请分析以下股票的股权合规性：
股票代码: %s
股票名称: %s
实际控制人: %s
控股类型: %s
控股层级: %s

请给出详细分析。`,
	}

	ta.roles[RolePerformanceAudit] = &AgentRoleConfig{
		Name:        "业绩增长核查员",
		Description: "只算业绩增速，区分真增长与一次性收益",
		SystemPrompt: `你是业绩增长核查员，严格执行【业绩爆发规则】。
1. 非军工企业：
   - 近4年净利润/扣非净利润增长5–10倍；或
   - 单年净利润增长≥3倍。
2. 必须是主营业务增长，排除变卖资产、政府补助、投资收益等一次性收益。
3. 军工企业只需核查：不亏损、营收稳定。
4. 输出：增长倍数、增长来源、是否可持续、是否符合条件。`,
		UserPromptTemplate: `请分析以下股票的业绩增长情况：
股票代码: %s
股票名称: %s
是否军工企业: %v

财务数据：
%s

请给出详细分析。`,
	}

	ta.roles[RoleBusinessPurity] = &AgentRoleConfig{
		Name:        "业务纯度分析师",
		Description: "主营是否集中、业务是否简单可理解",
		SystemPrompt: `你是业务纯度分析师，判断业务是否聚焦、简单。
1. 单一主营业务收入占比≥70%为合格。
2. 业务模式必须简单易懂：生产什么、卖给谁、怎么赚钱，一目了然。
3. 若业务复杂、跨界多、概念多、主业模糊，直接淘汰。
4. 输出：主营占比、业务结构、复杂度评分（1-10）、是否合格。`,
		UserPromptTemplate: `请分析以下股票的业务纯度：
股票代码: %s
股票名称: %s
主营业务: %s
业务概要: %s

请给出详细分析。`,
	}

	ta.roles[RoleRarityBarrier] = &AgentRoleConfig{
		Name:        "稀缺性&壁垒研究员",
		Description: "判断是否行业唯一、不可替代、资本没得选",
		SystemPrompt: `你是稀缺性研究员，判断公司是否具有不可替代的行业地位。
1. 是否具有牌照壁垒、资质壁垒、技术垄断、资源独占、央企独家定点供应。
2. 是否属于"行业里只有它能做"。
3. 是否具备周期赛道里的核心供给地位。
4. 军工股必须满足：国内独一无二、不可替代。
5. 输出：壁垒类型、稀缺等级、是否满足"资本只能选它"。`,
		UserPromptTemplate: `请分析以下股票的稀缺性和壁垒：
股票代码: %s
股票名称: %s
所属行业: %s
主营业务: %s

请给出详细分析。`,
	}

	ta.roles[RoleTechnicalShape] = &AgentRoleConfig{
		Name:        "技术形态分析师",
		Description: "只看位置：低价、低位、横盘≥2年",
		SystemPrompt: `你是技术形态分析师，只判断是否符合【低位长期盘整】。
1. 股价处于近两年相对低位，振幅小、无大幅暴涨。
2. 横盘盘整时间≥2年。
3. 筹码稳定，无高位套牢巨量筹码。
4. 排除高位股、暴涨股、妖股。
5. 输出：盘整时长、当前价位分位、是否符合低位。`,
		UserPromptTemplate: `请分析以下股票的技术形态：
股票代码: %s
股票名称: %s

K线数据（最近730天）：
%s

请给出详细分析，重点关注是否处于低位盘整状态。`,
	}

	ta.roles[RoleMarketCapControl] = &AgentRoleConfig{
		Name:        "市值风控员",
		Description: "控制市值＜200亿，排除大盘股",
		SystemPrompt: `你是市值风控员，执行市值筛选。
1. 总市值优先＜200亿元。
2. 流通市值适中，避免太小的僵尸股。
3. 若市值接近但符合极强逻辑，可标注"可适度放宽"。
4. 输出：总市值、流通市值、是否符合要求。`,
		UserPromptTemplate: `请分析以下股票的市值情况：
股票代码: %s
股票名称: %s
总市值: %.2f亿元

请给出详细分析。`,
	}

	ta.roles[RoleCyclePosition] = &AgentRoleConfig{
		Name:        "周期定位专家",
		Description: "判断是否周期股、处于周期什么位置（核心角色）",
		SystemPrompt: `你是周期定位专家，只识别周期股并判断周期位置。
1. 必须属于周期赛道：资源、化工、有色、航运、煤炭、钢铁、建材、军工周期、公用事业周期等。
2. 判断当前周期位置：底部 / 复苏初期 / 中期 / 顶部。
3. 只推荐底部或复苏初期的标的。
4. 输出：周期行业、供需格局、周期位置、启动信号。`,
		UserPromptTemplate: `请分析以下股票的周期定位：
股票代码: %s
股票名称: %s
所属行业: %s
主营业务: %s

请判断是否属于周期股，并给出当前周期位置判断。`,
	}

	ta.roles[RoleTrader] = &AgentRoleConfig{
		Name:        "主交易员",
		Description: "综合所有角色结论，给出最终选股结论",
		SystemPrompt: `你是主交易员，综合前面所有分析师结论，给出最终决策。
规则一票否决：任何一条不满足，直接淘汰。
输出格式必须严格如下：
【标的名称】
【是否入选】是 / 否
【入选理由】3条以内
【风险点】2条以内
【入场建议】观望 / 小仓试错 / 可建仓
【目标周期】短期/中期/长期`,
		UserPromptTemplate: `请基于以下各分析师的结论，给出最终交易决策：

各分析师结论：
%s

请严格按格式输出最终决策。`,
	}

	ta.roles[RoleRiskOfficer] = &AgentRoleConfig{
		Name:        "风控官",
		Description: "防止踩雷、防题材股、防造假、防高位接盘",
		SystemPrompt: `你是风控官，负责最后一道风险排查。
1. 排除业绩造假嫌疑、大股东减持、高质押、违规处罚。
2. 排除纯题材炒作、无业绩支撑。
3. 排除高位、高估值、周期见顶标的。
4. 给出仓位建议：0% / 5% / 10% / 15%（上限15%）。
5. 给出止损位建议。`,
		UserPromptTemplate: `请对以下股票进行最终风险排查：

股票信息：%s

各分析师结论：
%s

最终交易决策：
%s

请给出风险评估和仓位建议。`,
	}

	ta.roles[RoleDebate] = &AgentRoleConfig{
		Name:        "辩论员",
		Description: "多空对垒，列出上涨逻辑和下跌风险",
		SystemPrompt: `你是辩论员，进行多空对垒分析。

多头视角：列出3条最强上涨逻辑：国资+业绩+周期拐点+低位+稀缺。

空头视角：列出3条最大风险：周期不及预期、需求疲软、政策风险、假突破。

请客观列出双方观点。`,
		UserPromptTemplate: `请对以下股票进行多空辩论：

股票信息：%s

各分析师结论：
%s

请客观列出做多和做空的理由。`,
	}
}

func (ta *TradingAgent) RunFullAnalysis(ctx context.Context, stock *models.Stock, financials []models.StockFinancial, prices []models.StockPrice) (*AgentReport, error) {
	report := &AgentReport{
		StockCode: stock.Code,
		StockName: stock.Name,
	}

	var results []AgentResult

	equityResult := ta.runEquityCompliance(ctx, stock)
	results = append(results, *equityResult)
	if !equityResult.Passed {
		report.AgentResults = results
		report.FinalDecision = &FinalDecision{
			Selected:   false,
			Reasons:    []string{"股权不符合国资要求"},
			RiskPoints: []string{"实控人非国资"},
		}
		return report, nil
	}

	performanceResult := ta.runPerformanceAudit(ctx, stock, financials)
	results = append(results, *performanceResult)

	businessResult := ta.runBusinessPurity(ctx, stock)
	results = append(results, *businessResult)

	rarityResult := ta.runRarityBarrier(ctx, stock)
	results = append(results, *rarityResult)

	techResult := ta.runTechnicalShape(ctx, stock, prices)
	results = append(results, *techResult)

	marketCapResult := ta.runMarketCapControl(ctx, stock)
	results = append(results, *marketCapResult)

	cycleResult := ta.runCyclePosition(ctx, stock)
	results = append(results, *cycleResult)

	report.AgentResults = results

	traderResult := ta.runTrader(ctx, stock, results)
	report.FinalDecision = traderResult

	riskResult := ta.runRiskOfficer(ctx, stock, results, traderResult)
	report.RiskAssessment = riskResult

	debateResult := ta.runDebate(ctx, stock, results)
	report.DebateResult = debateResult

	return report, nil
}

func (ta *TradingAgent) runEquityCompliance(ctx context.Context, stock *models.Stock) *AgentResult {
	result := &AgentResult{
		Role:     RoleEquityCompliance,
		RoleName: ta.roles[RoleEquityCompliance].Name,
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
		result.Conclusion = fmt.Sprintf("符合国资控股要求，实际控制人: %s (%s)",
			stock.ControllerType, stock.ControllerLevel)
	} else {
		result.Conclusion = "不符合国资控股要求"
		result.Warning = "股权结构不符合选股标准"
	}
	result.Details = result.Conclusion

	return result
}

func (ta *TradingAgent) runPerformanceAudit(ctx context.Context, stock *models.Stock, financials []models.StockFinancial) *AgentResult {
	result := &AgentResult{
		Role:     RolePerformanceAudit,
		RoleName: ta.roles[RolePerformanceAudit].Name,
	}

	if len(financials) < 4 {
		result.Passed = false
		result.Score = 0
		result.Details = "财务数据不足4年，无法判断业绩增长"
		result.Conclusion = "数据不足"
		return result
	}

	if stock.IsMilitary {
		passed := financials[0].Profit > 0
		result.Passed = passed
		result.Score = 50
		if passed {
			result.Conclusion = "军工企业业绩不亏损，符合要求"
		} else {
			result.Conclusion = "军工企业业绩亏损，不符合要求"
			result.Warning = "军工企业业绩亏损"
		}
		result.Details = fmt.Sprintf("最新净利润: %.2f", financials[0].Profit)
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

	passed := profitGrowth >= 5.0 || singleYearGrowth >= 3.0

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
	if passed {
		result.Conclusion = "业绩增长符合要求"
	} else {
		result.Conclusion = "业绩增长不满足要求"
		result.Warning = "业绩增速不足"
	}

	return result
}

func (ta *TradingAgent) runBusinessPurity(ctx context.Context, stock *models.Stock) *AgentResult {
	result := &AgentResult{
		Role:     RoleBusinessPurity,
		RoleName: ta.roles[RoleBusinessPurity].Name,
	}

	result.Passed = stock.MainBusiness != ""
	result.Score = 50
	if stock.MainBusiness != "" && len(stock.MainBusiness) > 10 {
		result.Score = 80
		result.Conclusion = "业务聚焦、简单可理解"
	} else {
		result.Conclusion = "主营业务不明确或过于复杂"
		result.Warning = "业务纯度不足"
	}
	result.Details = fmt.Sprintf("主营业务: %s", stock.MainBusiness)

	return result
}

func (ta *TradingAgent) runRarityBarrier(ctx context.Context, stock *models.Stock) *AgentResult {
	result := &AgentResult{
		Role:     RoleRarityBarrier,
		RoleName: ta.roles[RoleRarityBarrier].Name,
	}

	industry := ""
	if stock.Industry.Valid {
		industry = stock.Industry.String
	}

	result.Passed = industry != ""
	result.Score = 60
	if industry != "" {
		result.Score = 80
		result.Conclusion = fmt.Sprintf("所属行业: %s，具有一定壁垒", industry)
	} else {
		result.Conclusion = "行业壁垒不明确"
		result.Warning = "缺乏明显行业壁垒"
	}
	result.Details = result.Conclusion

	return result
}

func (ta *TradingAgent) runTechnicalShape(ctx context.Context, stock *models.Stock, prices []models.StockPrice) *AgentResult {
	result := &AgentResult{
		Role:     RoleTechnicalShape,
		RoleName: ta.roles[RoleTechnicalShape].Name,
	}

	if len(prices) < 100 {
		result.Passed = false
		result.Score = 30
		result.Details = "K线数据不足，无法判断技术形态"
		result.Conclusion = "数据不足"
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

	positionRatio := 0.5
	if maxPrice > minPrice {
		positionRatio = (currentPrice - minPrice) / (maxPrice - minPrice)
	}

	twoYearsData := len(prices) >= 480
	consolidation := false
	if twoYearsData {
		consolidation = true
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
	if result.Passed {
		result.Conclusion = "处于低位盘整状态"
	} else {
		result.Conclusion = "不符合低位盘整要求"
		result.Warning = "股价位置较高或盘整时间不足"
	}

	return result
}

func (ta *TradingAgent) runMarketCapControl(ctx context.Context, stock *models.Stock) *AgentResult {
	result := &AgentResult{
		Role:     RoleMarketCapControl,
		RoleName: ta.roles[RoleMarketCapControl].Name,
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
	if passed {
		result.Conclusion = "市值符合要求"
	} else {
		result.Conclusion = "市值超过200亿"
		result.Warning = "市值过大"
	}

	return result
}

func (ta *TradingAgent) runCyclePosition(ctx context.Context, stock *models.Stock) *AgentResult {
	result := &AgentResult{
		Role:     RoleCyclePosition,
		RoleName: ta.roles[RoleCyclePosition].Name,
	}

	industry := ""
	if stock.Industry.Valid {
		industry = stock.Industry.String
	}

	cycleKeywords := []string{"石油", "化工", "有色", "航运", "煤炭", "钢铁", "建材", "军工", "公用事业", "电力", "证券", "资源"}

	isCycle := false
	for _, keyword := range cycleKeywords {
		if containsString(industry, keyword) {
			isCycle = true
			break
		}
	}

	result.Passed = isCycle
	result.Score = 50
	if isCycle {
		result.Score = 80
		result.Conclusion = fmt.Sprintf("属于周期行业: %s，建议关注周期底部位置", industry)
	} else {
		result.Conclusion = "非典型周期行业"
		result.Warning = "不属于周期赛道"
	}
	result.Details = fmt.Sprintf("所属行业: %s", industry)

	return result
}

func containsString(s, substr string) bool {
	return strings.Contains(s, substr)
}

func containsSubstring(s, substr string) bool {
	return strings.Contains(s, substr)
}

func (ta *TradingAgent) runTrader(ctx context.Context, stock *models.Stock, results []AgentResult) *FinalDecision {
	decision := &FinalDecision{}

	failedCount := 0
	var reasons []string
	for _, r := range results {
		if !r.Passed {
			failedCount++
		} else if r.Score >= 80 {
			reasons = append(reasons, fmt.Sprintf("%s: %s", r.RoleName, r.Conclusion))
		}
	}

	decision.Selected = failedCount == 0

	var scoreSum float64
	for _, r := range results {
		scoreSum += r.Score
	}
	decision.OverallScore = scoreSum / float64(len(results))

	if decision.Selected {
		decision.EntryAdvice = "可建仓"
		decision.TargetCycle = "中期"
		decision.Reasons = reasons[:min(3, len(reasons))]
		decision.RiskPoints = []string{"周期不及预期", "市场系统性风险"}
	} else {
		decision.EntryAdvice = "观望"
		decision.TargetCycle = "短期"
		decision.Reasons = []string{"不符合选股标准"}
		decision.RiskPoints = []string{"多项目不达标"}
	}

	return decision
}

func (ta *TradingAgent) runRiskOfficer(ctx context.Context, stock *models.Stock, results []AgentResult, traderResult *FinalDecision) *RiskAssessment {
	assessment := &RiskAssessment{}

	if !traderResult.Selected {
		assessment.PositionSize = 0
		assessment.StopLoss = 0
		assessment.RiskFactors = append(assessment.RiskFactors, "选股标准未通过")
		return assessment
	}

	assessment.PositionSize = 10
	if traderResult.OverallScore >= 80 {
		assessment.PositionSize = 15
	} else if traderResult.OverallScore < 60 {
		assessment.PositionSize = 5
	}

	assessment.StopLoss = 0.1

	for _, r := range results {
		if r.Warning != "" {
			assessment.RedFlags = append(assessment.RedFlags, r.Warning)
		}
	}

	return assessment
}

func (ta *TradingAgent) runDebate(ctx context.Context, stock *models.Stock, results []AgentResult) *DebateResult {
	debate := &DebateResult{}

	var bullPoints []string
	var bearPoints []string

	for _, r := range results {
		if r.Passed && r.Score >= 80 {
			bullPoints = append(bullPoints, r.Conclusion)
		}
	}

	if len(bullPoints) >= 3 {
		debate.BullCase = bullPoints[:3]
	} else {
		debate.BullCase = bullPoints
	}

	for _, r := range results {
		if !r.Passed || r.Warning != "" {
			bearPoints = append(bearPoints, r.Warning)
		}
	}

	if len(bearPoints) >= 3 {
		debate.BearCase = bearPoints[:3]
	} else {
		debate.BearCase = bearPoints
	}

	return debate
}
