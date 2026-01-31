package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/ducthangng/geofleet/ride-service/internal/handler/middleware"
	"github.com/ducthangng/geofleet/ride-service/internal/registry"
	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/lmittmann/tint"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/reflection"

	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	ride_v1 "github.com/ducthangng/geofleet-proto/gen/go/ride/v1"
)

var devenv string

func main() {

	// gather the configuration of the service
	cfg := singleton.ReadConfig(devenv)

	// start a global context
	ctx := context.Background()

	// connect to postgre database
	singleton.ConnectPostgre(ctx)

	listenedPort, err := net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Server.ServerHost, cfg.Server.Port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	err = singleton.RegisterWithConsul("ride-service-1", "ride-service", 50003)
	if err != nil {
		log.Fatalf("failed to subscribe to consul: %s", err.Error())
	}

	// Beautiful, colored console output
	logger := slog.New(tint.NewHandler(os.Stdout, &tint.Options{
		Level:      slog.LevelDebug,
		TimeFormat: "15:04:05", // Just show the time, not the full date
	}))

	s := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.NewSlogInterceptor(logger),
		),
	)

	rideHandler, err := registry.BuildHandlerSet(ctx)
	if err != nil {
		log.Println(err)
	}

	ride_v1.RegisterRideServiceServer(s, rideHandler)

	// 1. Khởi tạo Health Server
	healthServer := health.NewServer()

	// 2. Đăng ký Health Service vào gRPC Server của bạn
	healthpb.RegisterHealthServer(s, healthServer)

	// 3. Đặt trạng thái là SERVING (Đang hoạt động)
	// "user-service" ở đây phải khớp với Service Name bạn đăng ký trên Consul
	healthServer.SetServingStatus("ride-service", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	log.Printf("User Service đã đăng ký với Consul tại port %s", cfg.Server.Port)

	// for testing
	reflection.Register(s)

	// 4. Xử lý Graceful Shutdown (Hủy đăng ký khi tắt app)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		log.Println("Đang tắt Service...")
		// Hủy đăng ký trên Consul để Gateway không gọi vào nữa
		// (Thực hiện gọi client.Agent().ServiceDeregister(serviceID))
		s.GracefulStop()
		os.Exit(0)
	}()

	// 5. Start server
	if err := s.Serve(listenedPort); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
