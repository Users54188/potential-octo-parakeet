package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

type Database struct {
	DB *sql.DB
}

func NewDatabase(dbPath string) (*Database, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := InitSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &Database{DB: db}, nil
}

func (d *Database) Close() error {
	if d.DB != nil {
		return d.DB.Close()
	}
	return nil
}

func (d *Database) InsertKLine(kline KLineDB) error {
	query := `
		INSERT OR REPLACE INTO klines (symbol, period, timestamp, open, high, low, close, volume)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := d.DB.Exec(query, kline.Symbol, kline.Period, kline.Timestamp, kline.Open, kline.High, kline.Low, kline.Close, kline.Volume)
	return err
}

func (d *Database) InsertIndicator(indicator IndicatorDB) error {
	query := `
		INSERT OR REPLACE INTO indicators 
		(symbol, period, timestamp, ma5, ma20, ma60, rsi, macd, macd_signal, macd_hist, bb_upper, bb_middle, bb_lower)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := d.DB.Exec(query,
		indicator.Symbol, indicator.Period, indicator.Timestamp,
		indicator.MA5, indicator.MA20, indicator.MA60,
		indicator.RSI, indicator.MACD, indicator.MACDSignal, indicator.MACDHist,
		indicator.BBUpper, indicator.BBMiddle, indicator.BBLower,
	)
	return err
}

func (d *Database) InsertTrade(trade Trade) error {
	query := `
		INSERT INTO trades (symbol, side, price, quantity, amount, status, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := d.DB.Exec(query, trade.Symbol, trade.Side, trade.Price, trade.Quantity, trade.Amount, trade.Status, trade.Timestamp)
	return err
}

func (d *Database) InsertAnalysis(analysis AnalysisDB) error {
	query := `
		INSERT INTO analyses (symbol, timestamp, trend, risk, action, reason)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := d.DB.Exec(query, analysis.Symbol, analysis.Timestamp, analysis.Trend, analysis.Risk, analysis.Action, analysis.Reason)
	return err
}

func (d *Database) GetKLines(symbol, period string, limit int) ([]KLineDB, error) {
	query := `
		SELECT id, symbol, period, timestamp, open, high, low, close, volume, created_at
		FROM klines
		WHERE symbol = ? AND period = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`
	rows, err := d.DB.Query(query, symbol, period, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var klines []KLineDB
	for rows.Next() {
		var k KLineDB
		err := rows.Scan(&k.ID, &k.Symbol, &k.Period, &k.Timestamp, &k.Open, &k.High, &k.Low, &k.Close, &k.Volume, &k.CreatedAt)
		if err != nil {
			return nil, err
		}
		klines = append(klines, k)
	}

	return klines, nil
}

func (d *Database) GetLatestIndicator(symbol, period string) (*IndicatorDB, error) {
	query := `
		SELECT id, symbol, period, timestamp, ma5, ma20, ma60, rsi, macd, macd_signal, macd_hist, bb_upper, bb_middle, bb_lower, created_at
		FROM indicators
		WHERE symbol = ? AND period = ?
		ORDER BY timestamp DESC
		LIMIT 1
	`
	row := d.DB.QueryRow(query, symbol, period)

	var ind IndicatorDB
	err := row.Scan(
		&ind.ID, &ind.Symbol, &ind.Period, &ind.Timestamp,
		&ind.MA5, &ind.MA20, &ind.MA60,
		&ind.RSI, &ind.MACD, &ind.MACDSignal, &ind.MACDHist,
		&ind.BBUpper, &ind.BBMiddle, &ind.BBLower,
		&ind.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &ind, nil
}

func (d *Database) GetRecentTrades(limit int) ([]Trade, error) {
	query := `
		SELECT id, symbol, side, price, quantity, amount, status, timestamp, created_at
		FROM trades
		ORDER BY timestamp DESC
		LIMIT ?
	`
	rows, err := d.DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trades []Trade
	for rows.Next() {
		var t Trade
		err := rows.Scan(&t.ID, &t.Symbol, &t.Side, &t.Price, &t.Quantity, &t.Amount, &t.Status, &t.Timestamp, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		trades = append(trades, t)
	}

	return trades, nil
}

func (d *Database) SetConfig(key, value string) error {
	query := `
		INSERT OR REPLACE INTO config (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`
	_, err := d.DB.Exec(query, key, value)
	return err
}

func (d *Database) GetConfig(key string) (string, error) {
	query := `SELECT value FROM config WHERE key = ?`
	row := d.DB.QueryRow(query, key)

	var value string
	err := row.Scan(&value)
	if err != nil {
		return "", err
	}

	return value, nil
}
