package grpc

import (
	"context"
	"errors"
	"log"
	"net"
	"time"

	"github.com/Ayush-Vish/CloudSync/master/internal/auth"
	"github.com/Ayush-Vish/CloudSync/master/internal/models"
	pb "github.com/Ayush-Vish/CloudSync/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CloudSyncService struct {
	pb.UnimplementedCloudSyncServer
	DB *gorm.DB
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

	// --- SERVER-SIDE DUPLICATE CHECK ---
	var existingAgent models.Agent
	err := s.DB.Where("mac_address = ?", macAddress).First(&existingAgent).Error
	if err == nil {
		// An agent with this MAC address was found.
		log.Printf("Registration rejected: Agent with MAC address %s already exists (ID: %s)", macAddress, existingAgent.ID)
		return nil, status.Error(codes.AlreadyExists, "this machine has already been registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// An unexpected database error occurred.
		log.Printf("Database error during registration check: %v", err)
		return nil, status.Error(codes.Internal, "database error")
	}
	// If we reach here, it means err was gorm.ErrRecordNotFound, so we can proceed.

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
	}

	if err := s.DB.Create(&newAgent).Error; err != nil {
		log.Printf("Failed to create agent record: %v", err)
		return nil, status.Error(codes.Internal, "could not create agent in database")
	}

	tokenString, err := auth.GenerateJWT(newAgent.ID.String())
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

func (s *CloudSyncService) Heartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	agentID, ok := ctx.Value("agent_id").(string)
	if !ok || agentID == "" {
		// This should be caught by the interceptor, but it's a good safeguard.
		return nil, status.Error(codes.Unauthenticated, "agent ID not found in context")
	}

	log.Printf("Heartbeat received from agent: %s", agentID)

	// Get the agent's current IP address from the connection metadata.
	var agentIP *string
	p, ok := peer.FromContext(ctx)
	if ok {
		host, _, err := net.SplitHostPort(p.Addr.String())
		if err == nil {
			agentIP = &host
		}
	}

	// --- Core Logic: Update the agent's record in the database ---
	now := time.Now()
	res := s.DB.Model(&models.Agent{}).Where("id = ?", agentID).Updates(models.Agent{
		Status:        models.StatusActive,  // Mark the agent as active
		LastHeartbeat: &now,                 // Update the last heartbeat timestamp
		StorageUsed:   req.GetStorageUsed(), // Update the reported storage usage
		LastKnownIP:   agentIP,              // Update the last known IP address
	})

	if res.Error != nil {
		log.Printf("ERROR: Failed to update heartbeat for agent %s: %v", agentID, res.Error)
		return nil, status.Error(codes.Internal, "failed to update agent status")
	}

	if res.RowsAffected == 0 {
		log.Printf("WARN: Heartbeat from unknown agent ID: %s. Agent may need to re-register.", agentID)
		return nil, status.Error(codes.NotFound, "agent not found")
	}

	return &pb.HeartbeatResponse{
		Message: "Acknowledged",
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
	tokenString, err := auth.GenerateJWT(agent.ID.String())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate new token")
	}

	log.Printf("Successfully refreshed token for agent: %s", agentID)

	return &pb.RefreshTokenResponse{
		NewAgentToken: tokenString,
	}, nil
}
