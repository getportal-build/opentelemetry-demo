// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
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

type review struct {
	ProductID string    `json:"product_id"`
	Author    string    `json:"author"`
	Rating    int       `json:"rating"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	Email     string    `json:"email,omitempty"`
}

const schema = `CREATE TABLE IF NOT EXISTS reviews (
	id SERIAL PRIMARY KEY,
	product_id TEXT NOT NULL,
	author TEXT NOT NULL,
	rating INT NOT NULL CHECK (rating BETWEEN 1 AND 5),
	text TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS reviews_product_id_idx ON reviews (product_id);`

var (
	logger     = otelslog.NewLogger("reviews")
	db         *sql.DB
	emailAddr  = os.Getenv("EMAIL_ADDR")
	httpClient = &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport), Timeout: 5 * time.Second}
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

func listReviews(w http.ResponseWriter, r *http.Request) {
	productID := r.URL.Query().Get("product")
	if productID == "" {
		http.Error(w, "missing product query parameter", http.StatusBadRequest)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("demo.product.id", productID))

	rows, err := db.QueryContext(r.Context(),
		`SELECT product_id, author, rating, text, created_at FROM reviews
		 WHERE product_id = $1 ORDER BY created_at DESC`, productID)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to query reviews", slog.Any("error", err))
		http.Error(w, "failed to query reviews", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	reviews := []review{}
	for rows.Next() {
		var rv review
		if err := rows.Scan(&rv.ProductID, &rv.Author, &rv.Rating, &rv.Text, &rv.CreatedAt); err != nil {
			logger.ErrorContext(r.Context(), "failed to scan review", slog.Any("error", err))
			http.Error(w, "failed to read reviews", http.StatusInternalServerError)
			return
		}
		reviews = append(reviews, rv)
	}
	if err := rows.Err(); err != nil {
		logger.ErrorContext(r.Context(), "failed to read reviews", slog.Any("error", err))
		http.Error(w, "failed to read reviews", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, reviews)
}

func addReview(w http.ResponseWriter, r *http.Request) {
	var rv review
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&rv); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	if rv.ProductID == "" || rv.Author == "" || rv.Text == "" || rv.Rating < 1 || rv.Rating > 5 {
		http.Error(w, "product_id, author and text are required and rating must be 1-5", http.StatusBadRequest)
		return
	}
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("demo.product.id", rv.ProductID))

	err := db.QueryRowContext(r.Context(),
		`INSERT INTO reviews (product_id, author, rating, text) VALUES ($1, $2, $3, $4) RETURNING created_at`,
		rv.ProductID, rv.Author, rv.Rating, rv.Text).Scan(&rv.CreatedAt)
	if err != nil {
		logger.ErrorContext(r.Context(), "failed to insert review", slog.Any("error", err))
		http.Error(w, "failed to save review", http.StatusInternalServerError)
		return
	}

	logger.InfoContext(r.Context(), "review added", slog.String("demo.product.id", rv.ProductID))

	if rv.Email != "" {
		if err := sendThanks(r.Context(), rv); err != nil {
			logger.WarnContext(r.Context(), "failed to send review thank-you email",
				slog.String("demo.product.id", rv.ProductID), slog.Any("error", err))
		}
		rv.Email = ""
	}

	writeJSON(w, http.StatusCreated, rv)
}

func sendThanks(ctx context.Context, rv review) error {
	if emailAddr == "" {
		return errors.New("EMAIL_ADDR environment variable not set")
	}
	body, err := json.Marshal(map[string]any{
		"email": rv.Email,
		"review": map[string]any{
			"product_id": rv.ProductID,
			"author":     rv.Author,
			"rating":     rv.Rating,
		},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, emailAddr+"/send_review_thanks", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("email service returned %s", resp.Status)
	}
	return nil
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

	port := os.Getenv("REVIEWS_PORT")
	if port == "" {
		logger.Error("REVIEWS_PORT environment variable not set")
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /reviews", listReviews)
	mux.HandleFunc("POST /reviews", addReview)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           otelhttp.NewHandler(mux, "reviews"),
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

	logger.Info(fmt.Sprintf("Reviews HTTP server started on port: %s", port))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error(fmt.Sprintf("HTTP server failed: %v", err))
		os.Exit(1)
	}
}
