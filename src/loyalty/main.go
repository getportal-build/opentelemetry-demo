// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/XSAM/otelsql"
	_ "github.com/lib/pq"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/otelconf"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/log/global"
	semconv "go.opentelemetry.io/otel/semconv/v1.38.0"
	"go.opentelemetry.io/otel/trace"
)

type earnRequest struct {
	UserID  string  `json:"user_id"`
	OrderID string  `json:"order_id"`
	Amount  float64 `json:"amount"`
}

type balance struct {
	UserID string `json:"user_id"`
	Points int64  `json:"points"`
}

const schema = `CREATE TABLE IF NOT EXISTS loyalty_points (
	order_id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	points INT NOT NULL CHECK (points >= 0),
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS loyalty_points_user_id_idx ON loyalty_points (user_id);`

var (
	logger = otelslog.NewLogger("loyalty")
	db     *sql.DB
)

func initDatabase(ctx context.Context) error {
	connStr := os.Getenv("DB_CONNECTION_STRING")
	if connStr == "" {
		return errors.New("DB_CONNECTION_STRING environment variable not set")
	}

	dbAttrs := otelsql.WithAttributes(
		append(otelsql.AttributesFromDSN(connStr), semconv.DBSystemNamePostgreSQL)...,
	)

	var err error
	db, err = otelsql.Open("postgres", connStr, dbAttrs, otelsql.WithSpanOptions(otelsql.SpanOptions{
		OmitConnResetSession: true,
		OmitRows:             true,
	}))
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}
	if _, err := otelsql.RegisterDBStatsMetrics(db, dbAttrs); err != nil {
		return fmt.Errorf("failed to register database metrics: %w", err)
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	return nil
}

func userBalance(ctx context.Context, userID string) (balance, error) {
	b := balance{UserID: userID}
	err := db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(points), 0) FROM loyalty_points WHERE user_id = $1`, userID).Scan(&b.Points)
	return b, err
}

func getPoints(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user")
	if userID == "" {
		http.Error(w, "missing user query parameter", http.StatusBadRequest)
		return
	}
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(attribute.String("user.id", userID))

	b, err := userBalance(r.Context(), userID)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to query points", slog.Any("error", err))
		http.Error(w, "failed to query points", http.StatusInternalServerError)
		return
	}
	span.SetAttributes(attribute.Int64("demo.loyalty.points.balance", b.Points))

	writeJSON(w, http.StatusOK, b)
}

func earnPoints(w http.ResponseWriter, r *http.Request) {
	var req earnRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if req.UserID == "" || req.OrderID == "" || req.Amount < 0 {
		http.Error(w, "user_id and order_id are required and amount must not be negative", http.StatusBadRequest)
		return
	}
	points := int64(math.Floor(req.Amount))
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(
		attribute.String("user.id", req.UserID),
		attribute.String("demo.order.id", req.OrderID),
		attribute.Int64("demo.loyalty.points.earned", points),
	)

	if _, err := db.ExecContext(r.Context(),
		`INSERT INTO loyalty_points (order_id, user_id, points) VALUES ($1, $2, $3)
		 ON CONFLICT (order_id) DO NOTHING`,
		req.OrderID, req.UserID, points); err != nil {
		logger.ErrorContext(r.Context(), "failed to record points", slog.Any("error", err))
		http.Error(w, "failed to record points", http.StatusInternalServerError)
		return
	}

	b, err := userBalance(r.Context(), req.UserID)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to query points", slog.Any("error", err))
		http.Error(w, "failed to query points", http.StatusInternalServerError)
		return
	}
	span.SetAttributes(attribute.Int64("demo.loyalty.points.balance", b.Points))

	logger.InfoContext(r.Context(), "loyalty points earned",
		slog.String("demo.order.id", req.OrderID),
		slog.Int64("demo.loyalty.points.earned", points),
	)
	writeJSON(w, http.StatusOK, b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Error("failed to write response", slog.Any("error", err))
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sdk, err := otelconf.NewSDK(otelconf.WithContext(ctx))
	if err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize OpenTelemetry SDK: %v", err))
		os.Exit(1)
	}
	defer func() {
		if err := sdk.Shutdown(context.Background()); err != nil {
			logger.Error(fmt.Sprintf("Error shutting down OpenTelemetry SDK: %v", err))
		}
	}()
	otel.SetTracerProvider(sdk.TracerProvider())
	otel.SetMeterProvider(sdk.MeterProvider())
	global.SetLoggerProvider(sdk.LoggerProvider())
	otel.SetTextMapPropagator(sdk.Propagator())

	if err := initDatabase(ctx); err != nil {
		logger.Error(fmt.Sprintf("Error initializing database: %v", err))
		os.Exit(1)
	}
	defer db.Close()

	port := os.Getenv("LOYALTY_PORT")
	if port == "" {
		logger.Error("LOYALTY_PORT environment variable not set")
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /points", getPoints)
	mux.HandleFunc("POST /points", earnPoints)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           otelhttp.NewHandler(mux, "loyalty"),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error(fmt.Sprintf("Error shutting down HTTP server: %v", err))
		}
	}()

	logger.Info(fmt.Sprintf("Loyalty HTTP server started on port: %s", port))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(fmt.Sprintf("HTTP server failed: %v", err))
		os.Exit(1)
	}
}
