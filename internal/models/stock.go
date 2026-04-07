package models

import (
	"database/sql"
	"time"
)

type Stock struct {
	ID              int64          `json:"id" gorm:"primaryKey"`
	Code            string         `json:"code" gorm:"uniqueIndex;not null"`
	Name            string         `json:"name" gorm:"not null"`
	Industry        sql.NullString `json:"industry"`
	MarketCap       float64        `json:"market_cap"`
	ControllerType  string         `json:"controller_type"`
	ControllerLevel string         `json:"controller_level"`
	BusinessSummary string         `json:"business_summary"`
	MainBusiness    string         `json:"main_business"`
	ListedDate      sql.NullTime   `json:"listed_date"`
	IsMilitary      bool           `json:"is_military"`
	IsValid         bool           `json:"is_valid" gorm:"default:true"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	Financials []StockFinancial `json:"financials,omitempty" gorm:"foreignKey:StockID"`
	Prices     []StockPrice     `json:"prices,omitempty" gorm:"foreignKey:StockID"`
	Controller *StockController `json:"controller,omitempty" gorm:"foreignKey:StockID"`
}

type StockFinancial struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	StockID      int64     `json:"stock_id" gorm:"index"`
	ReportDate   time.Time `json:"report_date" gorm:"index"`
	Revenue      float64   `json:"revenue"`
	Profit       float64   `json:"profit"`
	TotalAssets  float64   `json:"total_assets"`
	TotalDebt    float64   `json:"total_debt"`
	ROE          float64   `json:"roe"`
	GrossMargin  float64   `json:"gross_margin"`
	NetMargin    float64   `json:"net_margin"`
	DebtRatio    float64   `json:"debt_ratio"`
	CurrentRatio float64   `json:"current_ratio"`
	QuickRatio   float64   `json:"quick_ratio"`
	CreatedAt    time.Time `json:"created_at"`
}

type StockPrice struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	StockID    int64     `json:"stock_id" gorm:"index"`
	TradeDate  time.Time `json:"trade_date" gorm:"index"`
	OpenPrice  float64   `json:"open_price"`
	HighPrice  float64   `json:"high_price"`
	LowPrice   float64   `json:"low_price"`
	ClosePrice float64   `json:"close_price"`
	Volume     int64     `json:"volume"`
	Amount     float64   `json:"amount"`
	Amplitude  float64   `json:"amplitude"`
	ChangePct  float64   `json:"change_pct"`
	CreatedAt  time.Time `json:"created_at"`
}

type StockController struct {
	ID              int64     `json:"id" gorm:"primaryKey"`
	StockID         int64     `json:"stock_id" gorm:"index"`
	ControllerName  string    `json:"controller_name"`
	ControllerType  string    `json:"controller_type"`
	ControllerLevel string    `json:"controller_level"`
	HoldingRatio    float64   `json:"holding_ratio"`
	IsStateOwned    bool      `json:"is_state_owned"`
	Remark          string    `json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
}

type Report struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	StockID    int64     `json:"stock_id" gorm:"index"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Summary    string    `json:"summary"`
	ReportType string    `json:"report_type" gorm:"column:report_type"`
	Principles string    `json:"principles" gorm:"type:jsonb"`
	Score      string    `json:"score" gorm:"type:jsonb"`
	Tags       string    `json:"tags" gorm:"type:text"`
	CreatedAt  time.Time `json:"created_at"`

	Stock *Stock `json:"stock,omitempty" gorm:"foreignKey:StockID"`
}

type UserQuery struct {
	ID           int64     `json:"id" gorm:"primaryKey"`
	StockID      int64     `json:"stock_id" gorm:"index"`
	QueryText    string    `json:"query_text"`
	ResponseText string    `json:"response_text"`
	ModelUsed    string    `json:"model_used"`
	TokensUsed   int       `json:"tokens_used"`
	CreatedAt    time.Time `json:"created_at"`
}

type SystemConfig struct {
	ID          int64     `json:"id" gorm:"primaryKey"`
	ConfigKey   string    `json:"config_key" gorm:"uniqueIndex"`
	ConfigValue string    `json:"config_value"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DataSourceLog struct {
	ID         int64     `json:"id" gorm:"primaryKey"`
	SourceType string    `json:"source_type"`
	StockCode  string    `json:"stock_code"`
	DataType   string    `json:"data_type"`
	Status     string    `json:"status"`
	Message    string    `json:"message"`
	CreatedAt  time.Time `json:"created_at"`
}

type StockListResponse struct {
	Stocks     []Stock `json:"stocks"`
	Total      int64   `json:"total"`
	Page       int     `json:"page"`
	PageSize   int     `json:"page_size"`
	TotalPages int     `json:"total_pages"`
}

type ScreenerCriteria struct {
	ControllerTypes  []string  `json:"controller_types"`
	ControllerLevels []string  `json:"controller_levels"`
	MinMarketCap     float64   `json:"min_market_cap"`
	MaxMarketCap     float64   `json:"max_market_cap"`
	MinRevenueGrowth float64   `json:"min_revenue_growth"`
	MinProfitGrowth  float64   `json:"min_profit_growth"`
	MinROE           float64   `json:"min_roe"`
	MaxDebtRatio     float64   `json:"max_debt_ratio"`
	Industries       []string  `json:"industries"`
	IsMilitary       *bool     `json:"is_military"`
	ListedAfter      time.Time `json:"listed_after"`
}

type AnalysisResult struct {
	Stock          *Stock            `json:"stock"`
	Principles     []PrincipleResult `json:"principles"`
	OverallScore   float64           `json:"overall_score"`
	Recommendation string            `json:"recommendation"`
	RiskFactors    []string          `json:"risk_factors"`
}

type PrincipleResult struct {
	PrincipleID   int     `json:"principle_id"`
	PrincipleName string  `json:"principle_name"`
	Passed        bool    `json:"passed"`
	Score         float64 `json:"score"`
	Details       string  `json:"details"`
}
