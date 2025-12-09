package httpserver

import (
	"log"
	"net/http"

	"github.com/Ayush-Vish/CloudSync/master/internal/cluster"
	"github.com/Ayush-Vish/CloudSync/master/internal/metadata"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ChunkSize = 64 * 1024 * 1024 // 64 MB

type Server struct {
	router  *gin.Engine
	meta    *metadata.Manager
	cluster *cluster.AgentManager
}

func NewServer(meta *metadata.Manager, cluster *cluster.AgentManager) *Server {
	r := gin.Default()

	// Enable CORS so browsers can talk to us
	// This is critical for the initial handshake
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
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
	}

	s.registerRoutes()
	return s
}

func (s *Server) Run(addr string) error {
	return s.router.Run(addr)
}

func (s *Server) registerRoutes() {
	s.router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Browser calls this BEFORE uploading
	s.router.POST("/upload/initiate", s.handleInitiateUpload)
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
	availableAgents, err := s.cluster.SelectAgents(1)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "No storage agents available"})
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
