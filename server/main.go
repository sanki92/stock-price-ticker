package main

import (
	"fmt"
	"log"
	"math/rand"
	"net"
	"time"

	pb "github.com/sanki92/stock-price-ticker/proto"
	"google.golang.org/grpc"
)

type stockServer struct {
	pb.UnimplementedStockServiceServer
}

func (s *stockServer) StreamPrices(req *pb.StockRequest, stream pb.StockService_StreamPricesServer) error {
	symbol := req.GetSymbol()
	log.Printf("Client subscribed to %s prices", symbol)

	//fake prices
	for {
		price := 100 + rand.Float64()*20
		timestamp := time.Now().Unix()

		res := &pb.StockPrice{
			Symbol:    symbol,
			Price:     price,
			Timestamp: timestamp,
		}

		if err := stream.Send(res); err != nil {
			return err
		}

		time.Sleep(1 * time.Second)
	}
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterStockServiceServer(grpcServer, &stockServer{})

	fmt.Println("Stock server running on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed tp serve: %v", err)
	}
}
