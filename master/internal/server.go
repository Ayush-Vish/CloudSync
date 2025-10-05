package internal

import (
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ayush-Vish/CloudSync/master/internal/db"
	"github.com/Ayush-Vish/CloudSync/master/internal/grpc"
	"github.com/Ayush-Vish/CloudSync/master/internal/httpserver"

	pb "github.com/Ayush-Vish/CloudSync/proto"
	"github.com/gin-gonic/gin"
	grpcserv "google.golang.org/grpc"
)

func Run() error {
	config := db.PostgresConfig{
		DSN: "postgresql://neondb_owner:npg_lIJ5pnREm3Wg@ep-green-cherry-ae7e5e5n-pooler.c-2.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require",
	}

	database := db.Connect(config)
	db.RunMigrations(database)

	router := gin.Default()
	httpserver.RegisterRoutes(router, database)

	httpserver := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}
	// gRPC server
	gRPCServer := grpcserv.NewServer(
		grpcserv.UnaryInterceptor(grpc.AuthInterceptor),
	)
	pb.RegisterCloudSyncServer(gRPCServer, &grpc.CloudSyncService{
		DB: database,
	})
	lis, err := net.Listen("tcp", ":50051")

	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}
	go func() {
		log.Print("Starting gRPC server on :50051")
		if err := gRPCServer.Serve(lis); err != nil {
			log.Fatalf("Could not start gRPC server: %v\n", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Println("Starting HTTP server on :8080")
		if err := httpserver.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on :8080: %v\n", err)
		}
	}()

	<-stop

	// Shutdown gRPC server
	log.Println("Shutting down gRPC server...")
	gRPCServer.GracefulStop()

	log.Println("Shutting down the server...")
	if err := httpserver.Close(); err != nil {
		log.Fatalf("Server Close: %v", err)
		return err
	}
	log.Println("Closing database connection...")
	sqlDB, _ := database.DB()
	if err := sqlDB.Close(); err != nil {
		log.Fatalf("Failed to close DB: %v", err)
	}
	return nil
}
