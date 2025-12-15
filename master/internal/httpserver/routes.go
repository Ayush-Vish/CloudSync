package httpserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/Ayush-Vish/CloudSync/master/internal/auth"
	"github.com/Ayush-Vish/CloudSync/master/internal/cluster"
	"github.com/Ayush-Vish/CloudSync/master/internal/metadata"
	pb "github.com/Ayush-Vish/CloudSync/proto"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/gorm"
)

const ChunkSize = 1 * 1024 * 1024 // 1 MB

type Server struct {
	router  *gin.Engine
	meta    *metadata.Manager
	cluster *cluster.AgentManager
	db      *gorm.DB
}

func NewServer(meta *metadata.Manager, cluster *cluster.AgentManager, db *gorm.DB) *Server {
	r := gin.Default()

	// Enable CORS so browsers can talk to us
	// This is critical for the initial handshake

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	s := &Server{
		router:  r,
		meta:    meta,
		cluster: cluster,
		db:      db,
	}

	s.registerRoutes()
	return s
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}
func authMiddleware(requiredRoles ...auth.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try Cookie first
		tokenString, err := c.Cookie("auth_token")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "No auth cookie found"})
			return
		}

		// Validate Token (Using your existing auth package)
		claims, err := auth.ValidateJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		if len(requiredRoles) > 0 {
			isAuthorized := false
			for _, role := range requiredRoles {
				if claims.Role == role {
					isAuthorized = true
					break
				}
			}
			if !isAuthorized {
				c.AbortWithStatusJSON(403, gin.H{
					"error": "Insufficient permissions"})
			}
		}
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
func (s *Server) registerRoutes() {
	s.router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})
	authGroup := s.router.Group("/auth")
	{
		authGroup.POST("/register", s.handleRegister)
		authGroup.POST("/login", s.handleLogin)
		authGroup.POST("/logout", s.handleLogout)

		authGroup.GET("/me", authMiddleware(auth.RoleUser), s.handleMe)
	}
	// Browser calls this BEFORE uploading
	s.router.POST("/upload/initiate", s.handleInitiateUpload)
	s.router.GET("/files", s.handleListFiles)
	s.router.POST("/upload/complete", s.handleCompleteUpload)
	s.router.GET("/files/:file_id/download", s.handleGetDownloadManifest)
	s.router.DELETE("/files/:file_id", s.handleDeleteFile)

	// Debug
	s.router.GET("/debug/topology", s.handleGetTopology)
}

// Request Payload
type InitiateRequest struct {
	Filename string `json:"filename" binding:"required"`
	Size     uint64 `json:"size" binding:"required"`
}

// Response Payload Helper
type ChunkResponse struct {
	ChunkID              string `json:"chunk_id"`
	ChunkIndex           int    `json:"chunk_index"`
	PrimaryAgentHTTPAddr string `json:"primary_agent_http_addr"`
	UploadToken          string `json:"upload_token"`
}

func (s *Server) handleInitiateUpload(c *gin.Context) {
	var req InitiateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Calculate Chunks needed
	totalChunks := int((req.Size + ChunkSize - 1) / ChunkSize)
	if totalChunks == 0 {
		totalChunks = 1
	}

	// 2. Select Agents
	// We ask for at least 1 agent. In a real scenario with replication,
	// you might ask for 3 distinct agents per chunk.
	replicationFactor := 1
	if envFactor := os.Getenv("REPLICATION_FACTOR"); envFactor != "" {
		if val, err := strconv.Atoi(envFactor); err == nil {
			replicationFactor = val
		}
	}

	availableAgents, err := s.cluster.SelectAgents(replicationFactor)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": fmt.Sprintf("Not enough agents active. Required: %d", replicationFactor)})
		return
	}

	// 3. Create File Metadata (In-Memory & Log)
	fileID := uuid.New().String()
	err = s.meta.CreatePendingFile(fileID, req.Filename, req.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create metadata"})
		return
	}

	// 4. Generate Assignments
	responseChunks := make([]ChunkResponse, 0)

	for i := 0; i < totalChunks; i++ {
		// Round-robin assignment: If we have 2 agents and 4 chunks,
		// Chunk 0 -> Agent A, Chunk 1 -> Agent B, Chunk 2 -> Agent A...
		agent := availableAgents[i%len(availableAgents)]

		chunkID := uuid.New().String()
		token := uuid.New().String()
		if err := s.meta.AddChunkToFile(fileID, chunkID); err != nil {
			// Log error but maybe continue, or abort
			log.Printf("Error saving chunk metadata: %v", err)
		}
		s.meta.RegisterChunkLocation(chunkID, agent.ID)
		responseChunks = append(responseChunks, ChunkResponse{
			ChunkID:              chunkID,
			ChunkIndex:           i,
			PrimaryAgentHTTPAddr: agent.HTTPAddress,
			UploadToken:          token,
		})

		log.Printf("Assigning Chunk %d (File: %s) to Agent %s", i, fileID, agent.HTTPAddress)
	}

	// 5. Return JSON matching Frontend expectations
	c.JSON(http.StatusOK, gin.H{
		"file_id": fileID,
		"chunks":  responseChunks,
	})
}

func (s *Server) handleListFiles(c *gin.Context) {
	files := s.meta.ListFiles()

	// Return a clean JSON list
	c.JSON(http.StatusOK, gin.H{
		"files": files,
		"count": len(files),
	})
}

type CompleteRequest struct {
	FileID string `json:"file_id" binding:"required"`
}

func (s *Server) handleCompleteUpload(c *gin.Context) {
	var req CompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Mark as Available
	err := s.meta.CommitFile(req.FileID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "available"})
}
func (s *Server) handleGetDownloadManifest(c *gin.Context) {
	fileID := c.Param("file_id")

	// 1. Get File Metadata (Table of Contents)
	fileNode, err := s.meta.FindFile(fileID)
	if err != nil {
		c.JSON(404, gin.H{"error": "File not found"})
		return
	}

	type ChunkDownloadInfo struct {
		ChunkIndex  int    `json:"chunk_index"`
		DownloadURL string `json:"download_url"`
	}
	manifest := make([]ChunkDownloadInfo, 0)

	// 2. Resolve Locations for each Chunk
	for i, chunkID := range fileNode.Chunks {
		// Ask Metadata Manager who has this chunk
		// Note: You need to expose a method in Manager to get ChunkInfo!
		// For this step, let's assume we added s.meta.GetChunk(chunkID)
		chunkInfo, _ := s.meta.GetChunk(chunkID)

		var targetAgentAddr string
		found := false

		// Pick the first available agent
		for agentID := range chunkInfo.Locations {
			addr, err := s.cluster.GetAgentAddress(agentID)
			if err == nil {
				targetAgentAddr = addr
				found = true
				break
			}
		}

		if !found {
			c.JSON(500, gin.H{"error": "Data unavailable: No active agents hold chunk " + chunkID})
			return
		}

		manifest = append(manifest, ChunkDownloadInfo{
			ChunkIndex:  i,
			DownloadURL: fmt.Sprintf("%s/download/%s", targetAgentAddr, chunkID),
		})
	}

	c.JSON(200, gin.H{
		"filename": fileNode.Name,
		"size":     fileNode.Size,
		"chunks":   manifest,
	})
}

func (s *Server) handleDeleteFile(c *gin.Context) {
	fileID := c.Param("file_id")

	// 1. Find File Metadata (To get the list of chunks)
	log.Printf("Deleting the File ID:%s\n", fileID)
	fileNode, err := s.meta.FindFile(fileID)
	if err != nil {
		c.JSON(404, gin.H{"error": "File not found"})
		return
	}

	log.Printf("🗑️ Request to delete file: %s", fileNode.Name)

	// 2. Instruct Agents to Delete Chunks
	// We iterate through every chunk this file owns
	for _, chunkID := range fileNode.Chunks {
		chunkInfo, err := s.meta.GetChunk(chunkID)
		if err != nil {
			continue
		}

		for agentID := range chunkInfo.Locations {
			gRPCAddr, err := s.cluster.GetGRPCAddress(agentID)
			if err != nil {
				log.Printf("Skipping agent %s (No gRPC address found): %v", agentID, err)
				continue
			}
			log.Printf("--> Dialing Agent %s at %s to delete chunk %s", agentID, gRPCAddr, chunkID)
			conn, err := grpc.Dial(gRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				log.Printf("Failed to connect to agent %s: %v", agentID, err)
				continue
			}

			client := pb.NewCloudSyncClient(conn)
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_, err = client.DeleteChunk(ctx, &pb.DeleteChunkRequest{ChunkId: chunkID})
			cancel()
			conn.Close()

			if err != nil {
				log.Printf("⚠️ Agent %s failed to delete chunk: %v", agentID, err)
			} else {
				log.Printf("✅ Agent %s confirmed deletion of chunk %s", agentID, chunkID)
			}
		}
	}

	// 3. Delete Metadata
	if err := s.meta.DeleteFile(fileID); err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete metadata"})
		return
	}

	c.JSON(200, gin.H{"status": "deleted"})
}

func (s *Server) handleGetTopology(c *gin.Context) {
	graph := s.meta.GetTopologySnapshot()
	c.JSON(200, graph)
}
