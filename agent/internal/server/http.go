package server

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "github.com/Ayush-Vish/CloudSync/proto"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type DataServer struct {
	storageRoot  string
	router       *gin.Engine
	agentID      string
	masterClient pb.CloudSyncClient
}

func NewDataServer(storageRoot, agentID, masterAddr string) *DataServer {
	absPath, _ := filepath.Abs(storageRoot)

	// Connect to Master for reporting
	conn, err := grpc.NewClient(masterAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to Master: %v", err)
	}
	masterClient := pb.NewCloudSyncClient(conn)

	r := gin.Default()
	r.Use(corsMiddleware())

	s := &DataServer{
		storageRoot:  absPath,
		agentID:      agentID,
		router:       r,
		masterClient: masterClient,
	}
	s.registerRoutes()
	return s
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "PUT, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Upload-Token, X-Replication-Targets")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
func (s *DataServer) registerRoutes() {
	s.router.GET("/ping", func(c *gin.Context) { c.JSON(200, gin.H{"status": "online"}) })
	s.router.PUT("/upload/:file_id", s.handleFileUpload)
	s.router.GET("/download/:file_id", s.handleFileDownload)
}

func (s *DataServer) handleFileUpload(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File ID is required"})
		return
	}

	// 1. Save to Disk
	finalPath := filepath.Join(s.storageRoot, fileID+".dat")
	outFile, err := os.Create(finalPath)
	if err != nil {
		c.JSON(500, gin.H{"error": "Disk failure"})
		return
	}

	bytesWritten, err := io.Copy(outFile, c.Request.Body)
	outFile.Close()
	if err != nil {
		c.JSON(500, gin.H{"error": "Stream interrupted"})
		return
	}

	// 2. Trigger Replication & Report (Async)
	targetsHeader := c.GetHeader("X-Replication-Targets")

	if targetsHeader != "" {
		targets := strings.Split(targetsHeader, ",")

		// We run this in a goroutine so the user gets a fast response (200 OK),
		// but the system still ensures consistency by reporting to Master later.
		go func() {
			// A. Run Pipeline
			failedAgents := s.runReplicationPipeline(fileID, finalPath, targets)

			// B. Report to Master (Critical for Recovery)
			s.reportToMaster(fileID, failedAgents)
		}()
	}

	c.JSON(200, gin.H{"status": "stored", "size": bytesWritten})
}

// runReplicationPipeline connects to the next agent and pushes the data
func (s *DataServer) runReplicationPipeline(fileID, localPath string, targets []string) []string {
	if len(targets) == 0 {
		return nil
	}

	// This node is responsible for sending to the FIRST target
	nextTarget := targets[0]
	remainingTargets := targets[1:]

	log.Printf("🔄 Pipeline Start: Forwarding %s to %s", fileID, nextTarget)

	// 1. Connect to Next Agent
	conn, err := grpc.NewClient(nextTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("❌ Pipeline Start Failed: Could not dial %s", nextTarget)
		return []string{nextTarget} // The first guy failed
	}
	defer conn.Close()

	client := pb.NewCloudSyncClient(conn)
	stream, err := client.ReplicateChunk(context.Background())
	if err != nil {
		log.Printf("❌ Pipeline Start Failed: Stream error %s", nextTarget)
		return []string{nextTarget}
	}

	// 2. Send Header
	err = stream.Send(&pb.ChunkDataPacket{
		Payload: &pb.ChunkDataPacket_Header{
			Header: &pb.ChunkHeader{
				ChunkId:             fileID,
				FileId:              fileID,
				ForwardingAddresses: remainingTargets, // Pass the torch
			},
		},
	})
	if err != nil {
		return []string{nextTarget}
	}

	// 3. Stream Data
	file, err := os.Open(localPath)
	if err != nil {
		return nil
	} // Local disk error, not a network failure
	defer file.Close()

	buf := make([]byte, 1024*64)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}

		err = stream.Send(&pb.ChunkDataPacket{
			Payload: &pb.ChunkDataPacket_Data{Data: buf[:n]},
		})
		if err != nil {
			return []string{nextTarget}
		}
	}

	// 4. Close & Get Report from Downstream
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Printf("❌ Pipeline ended with error: %v", err)
		return []string{nextTarget}
	}

	// Success! Return whatever failures happened downstream (if any)
	return resp.FailedAgents
}
func (s *DataServer) Start(addr string) error {
	return s.router.Run(addr)
}
func (s *DataServer) handleFileDownload(c *gin.Context) {
	fileID := c.Param("file_id")
	if fileID == "" {
		c.JSON(400, gin.H{"error": "File ID required"})
		return
	}

	path := filepath.Join(s.storageRoot, fileID+".dat")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		c.JSON(404, gin.H{"error": "Chunk not found on this agent"})
		return
	}

	log.Printf("📤 Serving chunk: %s", fileID)

	// We force it to be an attachment so browsers don't try to play partial video chunks
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s.dat", fileID))
	c.File(path)
}
func (s *DataServer) reportToMaster(fileID string, failedAgents []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	isSuccess := len(failedAgents) == 0

	log.Printf("📝 Reporting to Master: File=%s, Success=%v, Failures=%v", fileID, isSuccess, failedAgents)

	_, err := s.masterClient.ReportReplicationStatus(ctx, &pb.ReplicationStatusRequest{
		FileId:         fileID,
		ChunkId:        fileID,
		PrimaryAgentId: s.agentID,
		Success:        isSuccess,
		FailedAgents:   failedAgents,
	})

	if err != nil {
		log.Printf("⚠️ Failed to report status to Master: %v", err)
	}
}
