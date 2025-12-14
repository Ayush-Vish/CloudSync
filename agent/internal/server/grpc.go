package server

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"

	pb "github.com/Ayush-Vish/CloudSync/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// this handles the interagent and master<->agent communication

type GRPCServer struct {
	pb.UnimplementedCloudSyncServer
	storagePath string
}

// NewGRPCServer creates the gRPC handler
func NewGRPCServer(storagePath string) *GRPCServer {
	return &GRPCServer{storagePath: storagePath}
}

// ReplicateChunk handles the pipeline: Receive -> Write -> Forward
func (s *GRPCServer) ReplicateChunk(stream pb.CloudSync_ReplicateChunkServer) error {
	// 1. Read Header (First message)
	firstMsg, err := stream.Recv()
	if err != nil {
		return err
	}
	header := firstMsg.GetHeader()
	if header == nil {
		return log.Output(2, "Missing header in replication stream")
	}

	// 2. Prepare next hop (if any)
	var nextStream pb.CloudSync_ReplicateChunkClient
	var nextConn *grpc.ClientConn

	// We loop through targets until we find one that works.
	// If Agent B is dead, we try Agent C immediately.
	targets := header.ForwardingAddresses
	var failedAgents []string

	for i, targetAddr := range targets {
		log.Printf("🔗 Pipelining: Attempting to forward chunk %s to %s", header.ChunkId, targetAddr)

		conn, err := grpc.NewClient(targetAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("⚠️ Pipeline Warning: Could not dial %s: %v. Skipping...", targetAddr, err)
			failedAgents = append(failedAgents, targetAddr)
			continue
		}

		cl := pb.NewCloudSyncClient(conn)
		stream, err := cl.ReplicateChunk(context.Background())
		if err != nil {
			log.Printf("⚠️ Pipeline Warning: Connection accepted but stream failed to %s: %v. Skipping...", targetAddr, err)
			conn.Close()
			failedAgents = append(failedAgents, targetAddr)
			continue
		}

		remainingTargets := targets[i+1:]

		err = stream.Send(&pb.ChunkDataPacket{
			Payload: &pb.ChunkDataPacket_Header{
				Header: &pb.ChunkHeader{
					FileId:              header.FileId,
					ChunkId:             header.ChunkId,
					ForwardingAddresses: remainingTargets,
				},
			},
		})

		if err != nil {
			log.Printf("⚠️ Pipeline Warning: Failed to send header to %s. Skipping...", targetAddr)
			stream.CloseAndRecv()
			conn.Close()
			failedAgents = append(failedAgents, targetAddr)
			continue
		}
		// Break as soon as we find a working neighbor
		nextConn = conn
		nextStream = stream
		break
	}

	// 3. Data Loop (Read -> WriteDisk -> WriteNet)
	finalPath := filepath.Join(s.storagePath, header.ChunkId+".dat")
	file, err := os.Create(finalPath)
	if err != nil {
		return err
	}
	defer file.Close()

	for {
		msg, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		chunkBytes := msg.GetData()

		// A. Write to Local Disk
		file.Write(chunkBytes)

		// B. Forward to Next Agent
		if nextStream != nil {
			nextStream.Send(&pb.ChunkDataPacket{
				Payload: &pb.ChunkDataPacket_Data{Data: chunkBytes},
			})
		}
	}

	// 4. Cleanup
	if nextStream != nil {
		resp, err := nextStream.CloseAndRecv()
		if err != nil {
			log.Printf("⚠️ Error receiving response from next node: %v", err)

		} else {
			if len(resp.FailedAgents) > 0 {
				failedAgents = append(failedAgents, resp.FailedAgents...)
			}
		}
		nextConn.Close()
	}

	log.Printf("✅ Chunk %s replicated successfully via gRPC", header.ChunkId)
	return stream.SendAndClose(&pb.ReplicationResponse{
		Success:      true,
		FailedAgents: failedAgents,
	})
}

// DeleteChunk handles deletion requests from the Master
func (s *GRPCServer) DeleteChunk(ctx context.Context, req *pb.DeleteChunkRequest) (*pb.DeleteChunkResponse, error) {
	chunkID := req.GetChunkId()
	path := filepath.Join(s.storagePath, chunkID+".dat")

	log.Printf("🗑️ Deleting chunk: %s", chunkID)

	// Attempt to remove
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
