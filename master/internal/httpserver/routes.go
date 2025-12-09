package httpserver

import (
	"net/http"

	"github.com/Ayush-Vish/CloudSync/master/internal/cluster"
	"github.com/Ayush-Vish/CloudSync/master/internal/metadata"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Server struct {
	router  *gin.Engine
	meta    *metadata.Manager
	cluster *cluster.AgentManager
}

func NewServer(meta *metadata.Manager, cluster *cluster.AgentManager) *Server {
	r := gin.Default()

	// Enable CORS so browsers can talk to us
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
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

func (s *Server) handleInitiateUpload(c *gin.Context) {
	var req InitiateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Find 3 Agents (Replication Factor)
	// For MVP, we just need 1 primary to accept the HTTP upload
	agents, err := s.cluster.SelectAgents(1)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "No storage agents available"})
		return
	}
	primaryAgent := agents[0]

	// 2. Generate a unique FileID and Upload Token
	fileID := uuid.New().String()
	uploadToken := uuid.New().String()

	// 3. (TODO) Save this pending intent to s.meta (In-Memory Metadata)
	err = s.meta.CreatePendingFile(fileID, req.Filename, req.Size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create metadata"})
		return
	}

	// 4. Return the Direct Upload URL to the Browser
	// The browser will PUT the file to this URL
	// Format: http://<agent-ip>:8080/upload/<file_id>?token=<token>
	c.JSON(http.StatusOK, gin.H{
		"file_id":      fileID,
		"upload_token": uploadToken,
		"target_url":   primaryAgent.HTTPAddress + "/upload/" + fileID,
	})
}
