package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	route_guide "github.com/d4vz/golang-learn-grpc/internal/routeguide"
	"google.golang.org/grpc"
)

func main() {
	port := os.Getenv("PORT")
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	defer listener.Close()

	grpcServer := grpc.NewServer()
	route_guide.RegisterRouteGuideServer(grpcServer, route_guide.NewRouteGuideServer())
	grpcServer.Serve(listener)

	var opts []grpc.DialOption
	conn, err := grpc.NewClient(fmt.Sprintf("localhost:%s", port), opts...)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	routeGuideClient := route_guide.NewRouteGuideClient(conn)
	routeGuideClient.GetFeature(context.Background(), &route_guide.Point{Latitude: 1, Longitude: 2})

}
