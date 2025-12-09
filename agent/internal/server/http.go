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

	pb "github.com/Ayush-Vish/CloudSync/proto"
	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type DataServer struct {
	storageRoot string
	router      *gin.Engine
}

func NewDataServer(storageRoot string) *DataServer {
	absPath, err := filepath.Abs(storageRoot)
	if err == nil {
		storageRoot = absPath
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	s := &DataServer{
		storageRoot: storageRoot,
		router:      r,
	}
	s.registerRoutes()
	return s
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "PUT, POST, OPTIONS")
		// Allow the custom header for replication targets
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
	log.Printf("📥 Incoming upload: %s -> %s", fileID, finalPath)

	outFile, err := os.Create(finalPath)
	if err != nil {
		log.Printf("Disk Error: %v", err)
		c.JSON(500, gin.H{"error": "Disk I/O error"})
		return
	}

	// Stream write to disk
	bytesWritten, err := io.Copy(outFile, c.Request.Body)
	outFile.Close() // Close immediately to flush to disk
	if err != nil {
		log.Printf("Stream Error: %v", err)
		c.JSON(500, gin.H{"error": "Upload interrupted"})
		return
	}

	// 2. Trigger Replication (The Pipeline)
	// The client sends "IP:Port,IP:Port" in this header
	targetsHeader := c.GetHeader("X-Replication-Targets")

	if targetsHeader != "" {
		targets := strings.Split(targetsHeader, ",")
		// Run replication in background so we don't block the HTTP response
		go s.startReplicationPipeline(fileID, finalPath, targets)
	}

	c.JSON(200, gin.H{"status": "stored", "size": bytesWritten})
}

// startReplicationPipeline connects to the next agent and pushes the data
func (s *DataServer) startReplicationPipeline(fileID, localPath string, targets []string) {
	if len(targets) == 0 {
		return
	}

	// Pop the first target (Next Hop)
	nextTarget := targets[0]
	remainingTargets := targets[1:]

	log.Printf("🔄 Pipelining: Forwarding %s to %s (Remaining: %d)", fileID, nextTarget, len(remainingTargets))

	// 1. Connect to Next Agent via gRPC
	conn, err := grpc.Dial(nextTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("❌ Pipeline connection failed: %v", err)
		return
	}
	defer conn.Close()

	client := pb.NewCloudSyncClient(conn)
	stream, err := client.ReplicateChunk(context.Background())
	if err != nil {
		log.Printf("❌ Pipeline stream failed: %v", err)
		return
	}

	// 2. Send Header
	err = stream.Send(&pb.ChunkDataPacket{
		Payload: &pb.ChunkDataPacket_Header{
			Header: &pb.ChunkHeader{
				ChunkId:             fileID, // Using FileID as ChunkID for simplicity
				ForwardingAddresses: remainingTargets,
			},
		},
	})
	if err != nil {
		log.Printf("❌ Failed to send pipeline header: %v", err)
		return
	}

	// 3. Stream Data from Disk -> gRPC
	file, err := os.Open(localPath)
	if err != nil {
		log.Printf("❌ Could not read local file for replication: %v", err)
		return
	}
	defer file.Close()

	buffer := make([]byte, 1024*1024) // 1MB Buffer
	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("❌ Error reading file: %v", err)
			return
		}

		err = stream.Send(&pb.ChunkDataPacket{
			Payload: &pb.ChunkDataPacket_Data{
				Data: buffer[:n],
			},
		})
		if err != nil {
			log.Printf("❌ Error sending chunk data: %v", err)
			return
		}
	}

	// 4. Close and Check Status
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Printf("❌ Pipeline reported error: %v", err)
	} else if resp.Success {
		log.Printf("✅ Pipeline success for %s", fileID)
	}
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
