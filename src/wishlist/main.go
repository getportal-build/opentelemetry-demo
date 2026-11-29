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

type wish struct {
	SessionID string    `json:"session_id"`
	ProductID string    `json:"product_id"`
	CreatedAt time.Time `json:"created_at"`
}

const schema = `CREATE TABLE IF NOT EXISTS wishes (
	session_id TEXT NOT NULL,
	product_id TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	PRIMARY KEY (session_id, product_id)
);`

var (
	logger = otelslog.NewLogger("wishlist")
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

func listWishes(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session")
	if sessionID == "" {
		http.Error(w, "missing session query parameter", http.StatusBadRequest)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("user.id", sessionID))

	rows, err := db.QueryContext(r.Context(),
		`SELECT session_id, product_id, created_at FROM wishes
		 WHERE session_id = $1 ORDER BY created_at DESC`, sessionID)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to query wishes", slog.Any("error", err))
		http.Error(w, "failed to query wishlist", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	wishes := []wish{}
	for rows.Next() {
		var ws wish
		if err := rows.Scan(&ws.SessionID, &ws.ProductID, &ws.CreatedAt); err != nil {
			logger.ErrorContext(r.Context(), "failed to scan wish", slog.Any("error", err))
			http.Error(w, "failed to read wishlist", http.StatusInternalServerError)
			return
		}
		wishes = append(wishes, ws)
	}
	if err := rows.Err(); err != nil {
		logger.ErrorContext(r.Context(), "failed to read wishes", slog.Any("error", err))
		http.Error(w, "failed to read wishlist", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, wishes)
}

func addWish(w http.ResponseWriter, r *http.Request) {
	var ws wish
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&ws); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if ws.SessionID == "" || ws.ProductID == "" {
		http.Error(w, "session_id and product_id are required", http.StatusBadRequest)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(
		attribute.String("user.id", ws.SessionID),
		attribute.String("demo.product.id", ws.ProductID),
	)

	err := db.QueryRowContext(r.Context(),
		`INSERT INTO wishes (session_id, product_id) VALUES ($1, $2)
		 ON CONFLICT (session_id, product_id) DO UPDATE SET session_id = EXCLUDED.session_id
		 RETURNING created_at`,
		ws.SessionID, ws.ProductID).Scan(&ws.CreatedAt)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to insert wish", slog.Any("error", err))
		http.Error(w, "failed to save wish", http.StatusInternalServerError)
		return
	}

	logger.InfoContext(r.Context(), "wish added", slog.String("demo.product.id", ws.ProductID))
	writeJSON(w, http.StatusCreated, ws)
}

func removeWish(w http.ResponseWriter, r *http.Request) {
	sessionID := r.URL.Query().Get("session")
	productID := r.URL.Query().Get("product")
	if sessionID == "" || productID == "" {
		http.Error(w, "missing session or product query parameter", http.StatusBadRequest)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(
		attribute.String("user.id", sessionID),
		attribute.String("demo.product.id", productID),
	)

	if _, err := db.ExecContext(r.Context(),
		`DELETE FROM wishes WHERE session_id = $1 AND product_id = $2`, sessionID, productID); err != nil {
		logger.ErrorContext(r.Context(), "failed to delete wish", slog.Any("error", err))
		http.Error(w, "failed to remove wish", http.StatusInternalServerError)
		return
	}

	logger.InfoContext(r.Context(), "wish removed", slog.String("demo.product.id", productID))
	w.WriteHeader(http.StatusNoContent)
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

	port := os.Getenv("WISHLIST_PORT")
	if port == "" {
		logger.Error("WISHLIST_PORT environment variable not set")
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /wishlist", listWishes)
	mux.HandleFunc("POST /wishlist", addWish)
	mux.HandleFunc("DELETE /wishlist", removeWish)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           otelhttp.NewHandler(mux, "wishlist"),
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

	logger.Info(fmt.Sprintf("Wishlist HTTP server started on port: %s", port))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(fmt.Sprintf("HTTP server failed: %v", err))
		os.Exit(1)
	}
}
