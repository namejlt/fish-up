package database

import (
	"fmt"
	"time"

	"stock-analyzer/internal/config"
	"stock-analyzer/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DB struct {
	*gorm.DB
}

func NewDB(cfg *config.DatabaseConfig) (*DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return &DB{db}, nil
}

func (d *DB) AutoMigrate() error {
	return d.DB.Session(&gorm.Session{
		AllowGlobalUpdate: true,
	}).AutoMigrate(
		&models.Stock{},
		&models.StockFinancial{},
		&models.StockPrice{},
		&models.StockController{},
		&models.Report{},
		&models.UserQuery{},
		&models.SystemConfig{},
		&models.DataSourceLog{},
	)
}

func (d *DB) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (d *DB) GetStockByCode(code string) (*models.Stock, error) {
	var stock models.Stock
	result := d.DB.Where("code = ? AND is_valid = ?", code, true).First(&stock)
	if result.Error != nil {
		return nil, result.Error
	}
	return &stock, nil
}

func (d *DB) GetStocks(page, pageSize int) (*models.StockListResponse, error) {
	var stocks []models.Stock
	var total int64

	d.DB.Model(&models.Stock{}).Where("is_valid = ?", true).Count(&total)

	offset := (page - 1) * pageSize
	result := d.DB.Where("is_valid = ?", true).
		Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&stocks)

	if result.Error != nil {
		return nil, result.Error
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &models.StockListResponse{
		Stocks:     stocks,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (d *DB) CreateStock(stock *models.Stock) error {
	return d.DB.Create(stock).Error
}

func (d *DB) UpdateStock(stock *models.Stock) error {
	return d.DB.Save(stock).Error
}

func (d *DB) GetStockFinancials(stockID int64, years int) ([]models.StockFinancial, error) {
	var financials []models.StockFinancial
	cutoffDate := time.Now().AddDate(-years, 0, 0)

	result := d.DB.Where("stock_id = ? AND report_date >= ?", stockID, cutoffDate).
		Order("report_date DESC").
		Find(&financials)

	return financials, result.Error
}

func (d *DB) GetStockPrices(stockID int64, days int) ([]models.StockPrice, error) {
	var prices []models.StockPrice
	cutoffDate := time.Now().AddDate(0, 0, -days)

	result := d.DB.Where("stock_id = ? AND trade_date >= ?", stockID, cutoffDate).
		Order("trade_date ASC").
		Find(&prices)

	return prices, result.Error
}

func (d *DB) CreateReport(report *models.Report) error {
	return d.DB.Create(report).Error
}

func (d *DB) GetReportsByStockID(stockID int64) ([]models.Report, error) {
	var reports []models.Report
	result := d.DB.Where("stock_id = ?", stockID).
		Order("created_at DESC").
		Find(&reports)
	return reports, result.Error
}

func (d *DB) CreateUserQuery(query *models.UserQuery) error {
	return d.DB.Create(query).Error
}

func (d *DB) LogDataSource(sourceType, stockCode, dataType, status, message string) error {
	log := &models.DataSourceLog{
		SourceType: sourceType,
		StockCode:  stockCode,
		DataType:   dataType,
		Status:     status,
		Message:    message,
	}
	return d.DB.Create(log).Error
}

func (d *DB) GetConfig(key string) (string, error) {
	var config models.SystemConfig
	result := d.DB.Where("config_key = ?", key).First(&config)
	if result.Error != nil {
		return "", result.Error
	}
	return config.ConfigValue, nil
}

func (d *DB) SetConfig(key, value, description string) error {
	config := &models.SystemConfig{
		ConfigKey:   key,
		ConfigValue: value,
		Description: description,
	}
	return d.DB.Save(config).Error
}

func (d *DB) ScreenStocks(criteria *models.ScreenerCriteria) ([]models.Stock, error) {
	query := d.DB.Model(&models.Stock{}).Where("is_valid = ?", true)

	if len(criteria.ControllerTypes) > 0 {
		query = query.Where("controller_type IN ?", criteria.ControllerTypes)
	}

	if len(criteria.ControllerLevels) > 0 {
		query = query.Where("controller_level IN ?", criteria.ControllerLevels)
	}

	if criteria.MinMarketCap > 0 {
		query = query.Where("market_cap >= ?", criteria.MinMarketCap)
	}

	if criteria.MaxMarketCap > 0 {
		query = query.Where("market_cap <= ?", criteria.MaxMarketCap)
	}

	if len(criteria.Industries) > 0 {
		query = query.Where("industry IN ?", criteria.Industries)
	}

	if criteria.IsMilitary != nil {
		query = query.Where("is_military = ?", *criteria.IsMilitary)
	}

	if !criteria.ListedAfter.IsZero() {
		query = query.Where("listed_date >= ?", criteria.ListedAfter)
	}

	var stocks []models.Stock
	result := query.Order("market_cap ASC").Find(&stocks)

	return stocks, result.Error
}

func (d *DB) FirstOrCreateStock(stock *models.Stock) error {
	return d.DB.FirstOrCreate(stock, "code = ?", stock.Code).Error
}

func (d *DB) FirstOrCreatePrice(price *models.StockPrice) error {
	return d.DB.FirstOrCreate(price, "stock_id = ? AND trade_date = ?", price.StockID, price.TradeDate).Error
}

func (d *DB) FirstOrCreateFinancial(financial *models.StockFinancial) error {
	return d.DB.FirstOrCreate(financial, "stock_id = ? AND report_date = ?", financial.StockID, financial.ReportDate).Error
}
