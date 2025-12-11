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

// GRPCServer handles inter-agent and master-agent commands
type GRPCServer struct {
	pb.UnimplementedCloudSyncServer
	storagePath string
}

// NewGRPCServer creates the gRPC handler
// THIS IS THE FUNCTION MAIN.GO IS LOOKING FOR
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

	if len(header.ForwardingAddresses) > 0 {
		nextTarget := header.ForwardingAddresses[0]
		remainingTargets := header.ForwardingAddresses[1:]

		log.Printf("🔗 Pipelining: Forwarding chunk %s to %s", header.ChunkId, nextTarget)

		// Connect to the next agent
		nextConn, err = grpc.Dial(nextTarget, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err == nil {
			cl := pb.NewCloudSyncClient(nextConn)
			nextStream, _ = cl.ReplicateChunk(context.Background())

			// Send modified header forward
			nextStream.Send(&pb.ChunkDataPacket{
				Payload: &pb.ChunkDataPacket_Header{
					Header: &pb.ChunkHeader{
						FileId:              header.FileId,
						ChunkId:             header.ChunkId,
						ForwardingAddresses: remainingTargets,
					},
				},
			})
		} else {
			log.Printf("⚠️ Pipeline Broken: Could not connect to %s", nextTarget)
		}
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
		nextStream.CloseAndRecv()
		nextConn.Close()
	}

	log.Printf("✅ Chunk %s replicated successfully via gRPC", header.ChunkId)
	return stream.SendAndClose(&pb.ReplicationResponse{Success: true})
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
