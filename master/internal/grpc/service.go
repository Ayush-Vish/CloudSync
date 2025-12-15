package grpc

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/Ayush-Vish/CloudSync/master/internal/auth"
	"github.com/Ayush-Vish/CloudSync/master/internal/cluster"
	"github.com/Ayush-Vish/CloudSync/master/internal/metadata"
	"github.com/Ayush-Vish/CloudSync/master/internal/models"
	pb "github.com/Ayush-Vish/CloudSync/proto"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CloudSyncService struct {
	pb.UnimplementedCloudSyncServer
	DB              *gorm.DB
	MetadataManager *metadata.Manager
	AgentManager    *cluster.AgentManager
	StoragePath     string
}

func (s *CloudSyncService) Ping(ctx context.Context, req *pb.PingRequest) (*pb.PingReply, error) {

	return &pb.PingReply{
		Message: "Pong from grpc Server ",
	}, nil
}

func (s *CloudSyncService) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{
		Message: "Hello " + req.Name + " from grpc Server ",
	}, nil
}
func (s *CloudSyncService) RegisterAgent(ctx context.Context, req *pb.RegisterAgentRequest) (*pb.RegisterAgentResponse, error) {
	macAddress := req.GetMacAddress()
	if macAddress == "" {
		return nil, status.Error(codes.InvalidArgument, "MAC address is required for registration")
	}

	log.Printf("Received registration request from MAC address: %s", macAddress)

	email := req.GetOwnerEmail()
	if email == "" {
		// Fallback for dev: ensure there is at least one "admin" user
		email = "admin@cloudsync.com"
	}

	var user models.User
	// Find User by Email. If not found, CREATE one (Auto-provisioning for Dev ease)
	// In production, you would return an error if the user doesn't exist.
	if err := s.DB.Where("email = ?", email).FirstOrCreate(&user, models.User{
		Email:        email,
		Name:         "Agent Owner",
		Role:         models.RoleUser,
		PasswordHash: "placeholder", // In a real app, they register via Web UI first
	}).Error; err != nil {
		log.Printf("Failed to resolve user: %v", err)
		return nil, status.Error(codes.Internal, "failed to resolve owner")
	}
	var agentIP *string
	p, ok := peer.FromContext(ctx)
	if ok {
		host, _, err := net.SplitHostPort(p.Addr.String())
		if err == nil {
			agentIP = &host
		}
	}

	newAgent := models.Agent{
		MacAddress:          macAddress, // Store the MAC address
		TotalStorageOffered: req.GetTotalStorageOffered(),
		StoragePath:         req.GetStoragePath(),
		InitialUptime:       req.GetInitialUptime(),
		Status:              models.StatusInactive,
		LastKnownIP:         agentIP,
		UserID:              user.ID,
	}

	if err := s.DB.Create(&newAgent).Error; err != nil {
		log.Printf("Failed to create agent record: %v", err)
		return nil, status.Error(codes.Internal, "could not create agent in database")
	}

	tokenString, err := auth.GenerateJWT(newAgent.ID.String(), auth.RoleAgent)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate auth token")
	}

	log.Printf("Agent created successfully with ID: %s", newAgent.ID)

	return &pb.RegisterAgentResponse{
		AgentId:    newAgent.ID.String(),
		AgentToken: tokenString,
		Message:    "Registration successful",
	}, nil
}

func (s *CloudSyncService) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	agentID := req.GetAgentId()
	if agentID == "" {
		return nil, status.Error(codes.InvalidArgument, "agent ID is required")
	}

	log.Printf("Token refresh requested for agent ID: %s", agentID)

	// Verify the agent exists in the database.
	var agent models.Agent
	if err := s.DB.First(&agent, "id = ?", agentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "agent not found, cannot refresh token")
		}
		return nil, status.Error(codes.Internal, "database error")
	}

	// Generate a new token with a new expiration date.
	tokenString, err := auth.GenerateJWT(agent.ID.String(), auth.RoleAgent)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate new token")
	}

	log.Printf("Successfully refreshed token for agent: %s", agentID)

	return &pb.RefreshTokenResponse{
		NewAgentToken: tokenString,
	}, nil
}
func (s *CloudSyncService) Heartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	agentID, ok := ctx.Value("agent_id").(string)
	if !ok || agentID == "" {
		return nil, status.Error(codes.Unauthenticated, "agent ID not found in context")
	}

	// 1. Get IP from context
	p, _ := peer.FromContext(ctx)
	agentIP, _, _ := net.SplitHostPort(p.Addr.String())

	// 2. Determine HTTP Address
	// If the agent didn't send one (old version), guess port 8080
	httpAddr := req.GetAgentHttpAddress()
	if httpAddr == "" {
		httpAddr = fmt.Sprintf("http://%s:5000", agentIP)
	}

	// 3. Update Cluster Manager (In-Memory)
	s.AgentManager.RegisterHeartbeat(agentID, httpAddr, req.GetAgentGrpcAddress(), req.GetStorageUsed())

	// 4. Update Database (Persistent)
	// now := time.Now()
	// Note: We use a non-blocking update or just update status to avoid DB locking on every heartbeat
	// go func() {
	// 	s.DB.Model(&models.Agent{}).Where("id = ?", agentID).Updates(models.Agent{
	// 		Status:        models.StatusActive,
	// 		LastHeartbeat: &now,
	// 		StorageUsed:   req.GetStorageUsed(),
	// 		LastKnownIP:   &agentIP,
	// 	})
	// }()

	return &pb.HeartbeatResponse{Message: "Acknowledged"}, nil
}

func (s *CloudSyncService) InitiateUpload(ctx context.Context, req *pb.InitiateUploadRequest) (*pb.InitiateUploadResponse, error) {
	agents, err := s.AgentManager.SelectAgents(1)
	if err != nil {
		log.Printf("Allocation failed: %v", err)
		return nil, status.Errorf(codes.Unavailable, "no agents available: %v", err)
	}
	uploadToken := uuid.New().String()
	fileID := uuid.New().String()
	chunkID := uuid.New().String()
	chunkEntry := &pb.ChunkEntry{
		ChunkId:              chunkID,
		ChunkIndex:           0,
		PrimaryAgentHttpAddr: agents[0].HTTPAddress,
		UploadToken:          uploadToken,
	}
	log.Printf("Allocated upload %s to agent %s (%s)", fileID, agents[0].ID, agents[0].HTTPAddress)
	return &pb.InitiateUploadResponse{
		FileId: fileID,
		Chunks: []*pb.ChunkEntry{chunkEntry},
	}, nil
}

func (s *CloudSyncService) DeleteChunk(ctx context.Context, req *pb.DeleteChunkRequest) (*pb.DeleteChunkResponse, error) {
	chunkID := req.ChunkId
	path := filepath.Join(s.StoragePath, chunkID+".dat")
	log.Printf("🗑️ Deleting chunk: %s", chunkID)
	err := os.Remove(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &pb.DeleteChunkResponse{Success: true, Message: "File already gone"}, nil
		}
		log.Printf("Failed to delete chunk: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to delete file: %v", err)
	}

	return &pb.DeleteChunkResponse{Success: true, Message: "Deleted successfully"}, nil
}
func (s *CloudSyncService) ReportReplicationStatus(ctx context.Context, req *pb.ReplicationStatusRequest) (*pb.ReplicationStatusResponse, error) {
	log.Printf("📝 Replication Report for Chunk %s: Success=%v, Failures=%v",
		req.ChunkId, req.Success, req.FailedAgents)

	if !req.Success {
		// The Primary Agent itself failed to handle the data
		log.Printf("❌ Critical: Primary Agent failed upload for %s", req.ChunkId)
		return &pb.ReplicationStatusResponse{Ack: true, Command: "ABORT"}, nil
	}

	// 1. Commit Metadata
	// Mark the file as "Active" and record the Primary Agent as a holder
	// s.MetadataManager.ActivateChunk(req.ChunkId, req.PrimaryAgentId)

	// 2. Check for degraded state
	if len(req.FailedAgents) > 0 {
		log.Printf("⚠️ Chunk %s is under-replicated. Failed nodes: %v", req.ChunkId, req.FailedAgents)

		// 3. Trigger Repair (Simulated)
		// In a real system, you would add this to a job queue:
		// s.Replicator.ScheduleRepair(req.ChunkId, req.FailedAgents)

		return &pb.ReplicationStatusResponse{
			Ack:     true,
			Command: "REPLICATE_TO_NEW_NODE", // Hint to agent (optional)
		}, nil
	}

	return &pb.ReplicationStatusResponse{Ack: true, Command: "OK"}, nil
}
func (s *CloudSyncService) SendBlockReport(ctx context.Context, req *pb.BlockReportRequest) (*pb.BlockReportResponse, error) {
	agentID := req.GetAgentId()
	chunkIDs := req.GetChunkIds()

	log.Printf("📦 Block Report: Agent %s reports %d chunks.", agentID, len(chunkIDs))

	// Iterate through every chunk the agent claims to have
	for _, chunkID := range chunkIDs {
		// Register this location in the InMemory Store
		// This rebuilds the 'Locations' map that was lost during restart
		s.MetadataManager.RegisterChunkLocation(chunkID, agentID)
	}

	return &pb.BlockReportResponse{Success: true}, nil
}
