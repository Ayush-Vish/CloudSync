package client

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Ayush-Vish/CloudSync/agent/internal/config"
	pb "github.com/Ayush-Vish/CloudSync/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// AgentClient wraps the gRPC client and holds the agent's configuration.
type AgentClient struct {
	cfg        config.Config
	masterAddr string
	client     pb.CloudSyncClient
	conn       *grpc.ClientConn
}

// New creates a new AgentClient.
func New(cfg config.Config, masterAddr string) (*AgentClient, error) {
	ac := &AgentClient{
		cfg:        cfg,
		masterAddr: masterAddr,
	}

	conn, err := grpc.NewClient(masterAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(ac.authInterceptor),
	)
	if err != nil {
		return nil, fmt.Errorf("did not connect: %w", err)
	}

	ac.conn = conn
	ac.client = pb.NewCloudSyncClient(conn)
	return ac, nil
}

// Close closes the gRPC connection.
func (ac *AgentClient) Close() {
	if ac.conn != nil {
		ac.conn.Close()
	}
}

// Register sends registration details to the master and saves the config on success.
func (ac *AgentClient) Register(ctx context.Context, storage uint64, path string, uptime uint64, macAddress string , email string) error {
	req := &pb.RegisterAgentRequest{
		TotalStorageOffered: storage,
		StoragePath:         path,
		InitialUptime:       uptime,
		MacAddress:          macAddress,
		OwnerEmail: email,
	}
	resp, err := ac.client.RegisterAgent(ctx, req)
	if err != nil {
		return fmt.Errorf("could not register agent: %w", err)
	}

	newConfig := config.Config{
		AgentID:             resp.GetAgentId(),
		AuthToken:           resp.GetAgentToken(),
		MasterURL:           ac.masterAddr,
		TotalStorageOffered: storage,
		StoragePath:         path,
	}
	return config.SaveConfig(newConfig)
}

// StartHeartbeatLoop begins the main loop for sending heartbeats.
func (ac *AgentClient) StartHeartbeatLoop(ctx context.Context, advertisedHTTP, advertisedGRPC string) {
	log.Printf("Starting agent service for ID: %s. Press Ctrl+C to exit.", ac.cfg.AgentID)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rpcCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			log.Println("Sending heartbeat...")

			req := &pb.HeartbeatRequest{StorageUsed: 0,
				AgentHttpAddress: advertisedHTTP,
				AgentGrpcAddress: advertisedGRPC,
				AgentId:          ac.cfg.AgentID,
			} // Placeholder
			_, err := ac.client.Heartbeat(rpcCtx, req)
			if err != nil {
				log.Printf("ERROR: Could not send heartbeat: %v", err)
			} else {
				log.Printf("Heartbeat acknowledged by master.")
			}
			cancel()

		case <-ctx.Done():
			return
		}
	}
}

// authInterceptor attaches the JWT to every outgoing request.
func (ac *AgentClient) authInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	if method == "/cloudsync.CloudSync/RegisterAgent" || method == "/cloudsync.CloudSync/RefreshToken" {
		return invoker(ctx, method, req, reply, cc, opts...)
	}

	// First attempt
	ctxWithToken := metadata.AppendToOutgoingContext(ctx, "authorization", ac.cfg.AuthToken)
	err := invoker(ctxWithToken, method, req, reply, cc, opts...)

	// Check if the error is a token expiration error
	if s, ok := status.FromError(err); ok && s.Code() == codes.Unauthenticated && strings.Contains(s.Message(), "token has expired") {
		log.Println("Auth token expired, attempting to refresh...")

		// Attempt to refresh the token
		if refreshErr := ac.refreshToken(ctx); refreshErr != nil {
			log.Printf("ERROR: Failed to refresh token: %v", refreshErr)
			return err // Return the original expiration error
		}

		log.Println("Token refreshed successfully. Retrying original request...")

		// Retry the original request with the new token
		ctxWithNewToken := metadata.AppendToOutgoingContext(ctx, "authorization", ac.cfg.AuthToken)
		return invoker(ctxWithNewToken, method, req, reply, cc, opts...)
	}

	return err
}
func (ac *AgentClient) refreshToken(ctx context.Context) error {
	req := &pb.RefreshTokenRequest{AgentId: ac.cfg.AgentID}
	resp, err := ac.client.RefreshToken(ctx, req)
	if err != nil {
		return err
	}

	// Update the in-memory config
	ac.cfg.AuthToken = resp.GetNewAgentToken()

	// Persist the new token to the config file
	return config.SaveConfig(ac.cfg)
}
func (ac *AgentClient) ScanAndReportChunks(ctx context.Context, storagePath string) error {
	var chunkIDs []string

	// 1. Read the storage directory
	files, err := os.ReadDir(storagePath)
	if err != nil {
		return fmt.Errorf("failed to read storage dir: %w", err)
	}

	// 2. Filter and Format (file.dat -> file)
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".dat") {
			// Remove the extension to get the raw Chunk ID
			chunkID := strings.TrimSuffix(f.Name(), ".dat")
			chunkIDs = append(chunkIDs, chunkID)
		}
	}

	// Optimization: Don't spam the network if empty
	if len(chunkIDs) == 0 {
		return nil
	}

	log.Printf("📦 Sending Block Report: Found %d chunks on disk", len(chunkIDs))

	// 3. Call the RPC
	req := &pb.BlockReportRequest{
		AgentId:  ac.cfg.AgentID,
		ChunkIds: chunkIDs,
	}

	_, err = ac.client.SendBlockReport(ctx, req)
	if err != nil {
		log.Printf("❌ Failed to send block report: %v", err)
		return err
	}

	log.Println("✅ Block report accepted by Master")
	return nil
}
