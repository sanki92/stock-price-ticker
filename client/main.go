package main

import (
	"context"
	"fmt"
	"log"

	pb "github.com/sanki92/stock-price-ticker/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStockServiceClient(conn)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := client.StreamPrices(ctx, &pb.StockRequest{Symbol: "AAPL"})
	if err != nil {
		log.Fatalf("Error starting stream: %v", err)
	}

	fmt.Println("Streaming AAPL prices...")
	for {
		priceUpdate, err := stream.Recv()
		if err != nil {
			log.Printf("Stream ended: %v", err)
			break
		}
		fmt.Printf("[%d] %s: $%.2f\n", priceUpdate.GetTimestamp(), priceUpdate.GetSymbol(), priceUpdate.GetPrice())
	}
}
