// Demo change (portal Explore): checkout asks the ad service for an ad to show on the order confirmation.
package main

import (
	"context"
	"log/slog"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/open-telemetry/opentelemetry-demo/src/checkout/genproto/oteldemo"
)

// confirmationAd asks the ad service (at AD_ADDR) for an ad matching what was ordered.
func confirmationAd(ctx context.Context, productIDs []string) {
	conn, err := grpc.NewClient(os.Getenv("AD_ADDR"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.WarnContext(ctx, "ad service unreachable", "error", err)
		return
	}
	defer conn.Close()
	if _, err := pb.NewAdServiceClient(conn).GetAds(ctx, &pb.AdRequest{ContextKeys: productIDs}); err != nil {
		slog.WarnContext(ctx, "no ad for the confirmation", "error", err)
	}
}
