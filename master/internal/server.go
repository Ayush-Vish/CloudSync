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
		// Use env var in production!
		DSN: "postgresql://neondb_owner:npg_lIJ5pnREm3Wg@ep-green-cherry-ae7e5e5n-pooler.c-2.us-east-2.aws.neon.tech/neondb?sslmode=require&channel_binding=require",
	}
	database := db.Connect(config)
	// db.RunMigrations(database)
	// 2. Initialize Metadata
	if err := os.MkdirAll("./data", 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}
	metaMgr, err := metadata.NewManager("./data")
	if err != nil {
		log.Fatalf("Failed to initialize metadata manager: %v", err)
	}

	// 3. Initialize Cluster Manager
	agentMgr := cluster.NewAgentManager()

	// 4. Initialize HTTP & gRPC Servers
	httpServerWrapper := httpserver.NewServer(metaMgr, agentMgr, database)
	gRPCServer := grpcserv.NewServer(
		grpcserv.UnaryInterceptor(grpc.AuthInterceptor),
	)
	pb.RegisterCloudSyncServer(gRPCServer, &grpc.CloudSyncService{
		DB:              database,
		MetadataManager: metaMgr,
		AgentManager:    agentMgr,
	})

	// --- Start Listeners (Background) ---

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

	// --- Graceful Shutdown (BLOCKING) ---

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	log.Println("🚀 Master Node Running. Press Ctrl+C to stop.")

	// 🛑 THIS LINE PAUSES THE PROGRAM UNTIL YOU STOP IT
	<-stop

	log.Println("\n⚠️ Shutting down servers...")

	// 1. Save Metadata Snapshot (Critical!)
	log.Println("Saving metadata...")
	metaMgr.Close()

	// 2. Stop gRPC (Finish active requests)
	log.Println("Stopping gRPC...")
	gRPCServer.GracefulStop()

	// 3. Close Database
	if sqlDB, err := database.DB(); err == nil {
		log.Println("Closing Database...")
		sqlDB.Close()
	}

	log.Println("✅ Server exited properly")
	return nil
}
