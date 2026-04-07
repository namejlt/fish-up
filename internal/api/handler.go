package api

import (
	"net/http"
	"stock-analyzer/internal/analyzer"
	"stock-analyzer/internal/database"
	"stock-analyzer/internal/llm"
	"stock-analyzer/internal/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db       *database.DB
	analyzer *analyzer.Analyzer
	llmMgr   *llm.LLMManager
}

func NewHandler(db *database.DB, analyzer *analyzer.Analyzer, llmMgr *llm.LLMManager) *Handler {
	return &Handler{
		db:       db,
		analyzer: analyzer,
		llmMgr:   llmMgr,
	}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.HealthCheck)

	v1 := r.Group("/api/v1")
	{
		stocks := v1.Group("/stocks")
		{
			stocks.GET("", h.GetStocks)
			stocks.GET("/:code", h.GetStockByCode)
			stocks.GET("/:code/financials", h.GetStockFinancials)
			stocks.GET("/:code/prices", h.GetStockPrices)
			stocks.GET("/:code/reports", h.GetStockReports)
		}

		screener := v1.Group("/screener")
		{
			screener.GET("", h.ScreenStocks)
			screener.GET("/principles", h.GetPrinciples)
		}

		reports := v1.Group("/reports")
		{
			reports.POST("", h.CreateReport)
			reports.POST("/trading-agents", h.CreateTradingAgentsReport)
		}

		chat := v1.Group("/chat")
		{
			chat.POST("", h.Chat)
		}

		models := v1.Group("/models")
		{
			models.GET("", h.GetAvailableModels)
			models.POST("/switch", h.SwitchModel)
		}
	}
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Stock Analyzer API is running",
	})
}

func (h *Handler) GetStocks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	response, err := h.db.GetStocks(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetStockByCode(c *gin.Context) {
	code := c.Param("code")

	stock, err := h.db.GetStockByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	c.JSON(http.StatusOK, stock)
}

func (h *Handler) GetStockFinancials(c *gin.Context) {
	code := c.Param("code")
	years, _ := strconv.Atoi(c.DefaultQuery("years", "4"))

	stock, err := h.db.GetStockByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	financials, err := h.db.GetStockFinancials(stock.ID, years)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stock_code": code,
		"financials": financials,
	})
}

func (h *Handler) GetStockPrices(c *gin.Context) {
	code := c.Param("code")
	days, _ := strconv.Atoi(c.DefaultQuery("days", "365"))

	stock, err := h.db.GetStockByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	prices, err := h.db.GetStockPrices(stock.ID, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stock_code": code,
		"prices":     prices,
	})
}

func (h *Handler) GetStockReports(c *gin.Context) {
	code := c.Param("code")

	stock, err := h.db.GetStockByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stock not found"})
		return
	}

	reports, err := h.db.GetReportsByStockID(stock.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stock_code": code,
		"reports":    reports,
	})
}

func (h *Handler) ScreenStocks(c *gin.Context) {
	var criteria models.ScreenerCriteria

	if err := c.ShouldBindQuery(&criteria); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	stocks, err := h.db.ScreenStocks(&criteria)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"stocks": stocks,
		"total":  len(stocks),
	})
}

func (h *Handler) GetPrinciples(c *gin.Context) {
	principles := []map[string]interface{}{
		{
			"id":      1,
			"name":    "国企央企控股",
			"weight":  20,
			"summary": "国务院国资委控股的央企或省国资委控股的国企",
		},
		{
			"id":      2,
			"name":    "业绩增长要求",
			"weight":  25,
			"summary": "四年内业绩爆发式增长5-10倍，或单年三倍以上增长",
		},
		{
			"id":      3,
			"name":    "军工企业特殊标准",
			"weight":  10,
			"summary": "军工企业产品或服务国内独一无二，业绩不亏损",
		},
		{
			"id":      4,
			"name":    "主营集中度",
			"weight":  10,
			"summary": "主营占比集中，专注于一个领域",
		},
		{
			"id":      5,
			"name":    "业务模式简单",
			"weight":  5,
			"summary": "业务模式简单、可理解",
		},
		{
			"id":      6,
			"name":    "低价低位",
			"weight":  10,
			"summary": "低价低位，两年以上盘整",
		},
		{
			"id":      7,
			"name":    "市值要求",
			"weight":  10,
			"summary": "市值尽量小于200亿元",
		},
		{
			"id":      8,
			"name":    "行业独特优势",
			"weight":  10,
			"summary": "行业内有独特优势",
		},
	}

	c.JSON(http.StatusOK, gin.H{"principles": principles})
}

func (h *Handler) CreateReport(c *gin.Context) {
	var request struct {
		StockCode string `json:"stock_code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	analysis, err := h.analyzer.AnalyzeStock(request.StockCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	report, err := h.analyzer.GenerateReport(request.StockCode, analysis)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, report)
}

func (h *Handler) CreateTradingAgentsReport(c *gin.Context) {
	var request struct {
		StockCode string `json:"stock_code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	report, err := h.analyzer.AnalyzeStockWithTradingAgents(c.Request.Context(), request.StockCode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

type ChatRequest struct {
	StockCode    string `json:"stock_code" binding:"required"`
	UserQuestion string `json:"user_question" binding:"required"`
}

func (h *Handler) Chat(c *gin.Context) {
	var request ChatRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.analyzer.ChatWithStock(c.Request.Context(), request.StockCode, request.UserQuestion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"response": response,
		"model":    h.llmMgr.AvailableProviders(),
	})
}

func (h *Handler) GetAvailableModels(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"models": h.llmMgr.AvailableProviders(),
	})
}

func (h *Handler) SwitchModel(c *gin.Context) {
	var request struct {
		Model string `json:"model" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.llmMgr.UseProvider(request.Model); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Model switched successfully"})
}
