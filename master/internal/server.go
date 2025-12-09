package internal

import (
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ayush-Vish/CloudSync/master/internal/cluster"
	"github.com/Ayush-Vish/CloudSync/master/internal/db"
	"github.com/Ayush-Vish/CloudSync/master/internal/grpc"
	"github.com/Ayush-Vish/CloudSync/master/internal/httpserver"
	"github.com/Ayush-Vish/CloudSync/master/internal/metadata"

	pb "github.com/Ayush-Vish/CloudSync/proto"
	grpcserv "google.golang.org/grpc"
)

func Run() error {
	// 1. Initialize Database
	config := db.PostgresConfig{
		// Ideally load from env variables
		DSN: "postgresql://neondb_owner:npg_lIJ5pnREm3Wg@ep-green-cherry-ae7e5e5n-pooler.c-2.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require",
		// DSN: os.Getenv("DATABASE_DSN"),
	}
	database := db.Connect(config)
	// db.RunMigrations(database)

	// 2. Initialize In-Memory Metadata (The GFS Brain)
	if err := os.MkdirAll("./data", 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}
	metaMgr, err := metadata.NewManager("./data")
	if err != nil {
		log.Fatalf("Failed to initialize metadata manager: %v", err)
	}

	// 3. Initialize Cluster Manager (Tracks active Agents)
	agentMgr := cluster.NewAgentManager()

	// 4. Initialize HTTP Server (Control Plane for Browser)
	// We inject metadata and agent managers so the API can coordinate uploads.
	httpServerWrapper := httpserver.NewServer(metaMgr, agentMgr)

	// 5. Initialize gRPC Server (Internal Comm)
	gRPCServer := grpcserv.NewServer(
		grpcserv.UnaryInterceptor(grpc.AuthInterceptor),
	)

	pb.RegisterCloudSyncServer(gRPCServer, &grpc.CloudSyncService{
		DB:              database,
		MetadataManager: metaMgr,
		AgentManager:    agentMgr,
	})

	// --- Start Listeners ---

	// Start gRPC
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen on 50051: %v", err)
	}
	go func() {
		log.Print("Starting gRPC server on :50051")
		if err := gRPCServer.Serve(lis); err != nil {
			log.Fatalf("Could not start gRPC server: %v\n", err)
		}
	}()

	// Start HTTP
	go func() {
		log.Println("Starting HTTP server on :8080")
		if err := httpServerWrapper.Run(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on :8080: %v\n", err)
		}
	}()

	// --- Graceful Shutdown ---

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down servers...")
	gRPCServer.GracefulStop()

	if sqlDB, err := database.DB(); err == nil {
		sqlDB.Close()
	}

	log.Println("Server exited properly")
	return nil
}
