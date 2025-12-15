package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/Ayush-Vish/CloudSync/agent/internal/client"
	"github.com/Ayush-Vish/CloudSync/agent/internal/config"
	"github.com/Ayush-Vish/CloudSync/agent/internal/server"
	pb "github.com/Ayush-Vish/CloudSync/proto"
	"google.golang.org/grpc"

	"github.com/c2h5oh/datasize"
	"github.com/shirou/gopsutil/v3/host"
)

func main() {
	// this is for docker simulation
	if os.Getenv("AUTO_REGISTER") == "true" {
		handleAutoStart()
		return
	}

	if len(os.Args) < 2 {
		log.Fatalf("Expected 'register' or 'start' subcommands")
	}

	switch os.Args[1] {
	case "register":
		registerCmd := flag.NewFlagSet("register", flag.ExitOnError)
		masterAddr := registerCmd.String("master-url", "localhost:50051", "Master node address")
		registerCmd.Parse(os.Args[2:])
		handleInteractiveRegister(*masterAddr)

	case "start":
		handleStart()

	default:
		log.Fatalf("Unknown subcommand: %s. Expected 'register' or 'start'.", os.Args[1])
	}
}

// ---------------------------------------------------------------------
// 1. AUTOMATIC MODE (For Docker Simulation)
// ---------------------------------------------------------------------
func handleAutoStart() {
	masterAddr := os.Getenv("MASTER_ADDR")
	if masterAddr == "" {
		masterAddr = "master:50051"
	}

	storagePath := "/data/storage"
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		log.Printf("Warning: Failed to create storage dir: %v", err)
	}

	macAddress, err := getMacAddress()
	if err != nil {
		macAddress = "auto-" + fmt.Sprint(time.Now().UnixNano())
	}

	// FIX: Define a default email for auto-registered bots
	autoEmail := "bot@cloudsync.internal"

	log.Printf("🤖 Auto-Starting Agent (Master: %s, MAC: %s)", masterAddr, macAddress)

	storageSize := uint64(10 * 1024 * 1024 * 1024)
	uptime, _ := host.Uptime()

	// --- 1. ROBUST REGISTRATION LOOP ---
	for {
		// Try to load existing config first
		if _, err := config.LoadConfig(); err == nil {
			log.Println("✅ Found existing configuration. Skipping registration.")
			break
		}

		log.Println("🔄 Attempting to Register with Master...")

		c, err := client.New(config.Config{}, masterAddr)
		if err != nil {
			log.Printf("Connection error: %v. Retrying in 5s...", err)
			time.Sleep(10 * time.Second)
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)

		// FIX: Pass the autoEmail here
		err = c.Register(ctx, storageSize, storagePath, uptime, macAddress, autoEmail)
		cancel()
		c.Close()

		if err == nil {
			log.Println("✅ Registration Successful!")
			break
		}

		log.Printf("Registration failed (%v). Retrying in 5s...", err)
		time.Sleep(5 * time.Second)
	}

	// --- 2. Start Daemon ---
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("CRITICAL: Registered but could not load config: %v", err)
	}

	runDaemon(cfg, "", "")
}

// ---------------------------------------------------------------------
// 2. INTERACTIVE MODE (For Human Users)
// ---------------------------------------------------------------------

func handleInteractiveRegister(masterAddr string) {
	// Check if already registered
	if cfg, err := config.LoadConfig(); err == nil {
		log.Printf("An existing configuration was found for Agent ID: %s", cfg.AgentID)
		log.Println("To start the agent, please run: ./cloudsync-agent start")
		os.Exit(0)
	}

	macAddress, err := getMacAddress()
	if err != nil {
		log.Fatalf("Could not determine MAC address: %v", err)
	}
	defaultPath, _ := getDefaultStoragePath()

	answers := struct {
		StoragePath string
		StorageSize string
		Email       string
	}{}

	qs := []*survey.Question{
		{
			Name: "Email",
			Prompt: &survey.Input{
				Message: "Enter your User Email (to link this node):",
				Default: "admin@cloudsync.com",
			},
			Validate: survey.Required,
		},
		{
			Name: "StoragePath",
			Prompt: &survey.Input{
				Message: "Directory for CloudSync files:",
				Default: defaultPath,
			},
			Validate: survey.Required,
		},
		{
			Name: "StorageSize",
			Prompt: &survey.Input{
				Message: "Storage to offer? (e.g., 50GB)",
			},
			Validate: func(val interface{}) error {
				var v datasize.ByteSize
				return v.UnmarshalText([]byte(val.(string)))
			},
		},
	}

	if err := survey.Ask(qs, &answers); err != nil {
		log.Fatalf("Registration cancelled: %v", err)
	}

	// Create Directory
	if _, err := os.Stat(answers.StoragePath); os.IsNotExist(err) {
		if err := os.MkdirAll(answers.StoragePath, 0755); err != nil {
			log.Fatalf("Could not create directory: %v", err)
		}
	}

	var storageBytes datasize.ByteSize
	storageBytes.UnmarshalText([]byte(answers.StorageSize))
	uptime, _ := host.Uptime()

	c, err := client.New(config.Config{}, masterAddr)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// FIX: Pass answers.Email here
	if err := c.Register(ctx, uint64(storageBytes.Bytes()), answers.StoragePath, uptime, macAddress, answers.Email); err != nil {
		log.Fatalf("Registration failed: %v", err)
	}

	log.Println("\n✔ Registration successful! Run './cloudsync-agent start' to begin.")
}

func handleStart() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v. Run 'register' first.", err)
	}
	runDaemon(cfg, "", "")
}

func runDaemon(cfg config.Config, advertisedHTTP, advertisedGRPC string) {
	c, err := client.New(cfg, cfg.MasterURL)
	if err != nil {
		log.Fatalf("Failed to create gRPC client: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 2. Start HTTP Data Server (Port 5000)
	httpPort := "5000"
	dataServer := server.NewDataServer(cfg.StoragePath, cfg.AgentID, cfg.MasterURL)
	go func() {
		log.Printf("🚀 Starting HTTP Data Server on :%s", httpPort)
		if err := dataServer.Start(":" + httpPort); err != nil {
			log.Printf("HTTP Server Error: %v", err)
			cancel()
		}
	}()

	// 3. Start gRPC Server (Port 50052)
	grpcPort := "50052"
	grpcServer := server.NewGRPCServer(cfg.StoragePath)
	go func() {
		lis, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.Printf("Failed to listen for gRPC: %v", err)
			cancel()
			return
		}
		s := grpc.NewServer()
		pb.RegisterCloudSyncServer(s, grpcServer)
		log.Printf("🔌 Starting gRPC Agent Server on :%s", grpcPort)
		if err := s.Serve(lis); err != nil {
			log.Printf("gRPC Server Error: %v", err)
			cancel()
		}
	}()

	// 4. Construct Advertised Addresses
	if advertisedHTTP == "" {
		advertisedHTTP = fmt.Sprintf("http://localhost:%s", httpPort)
	}
	if advertisedGRPC == "" {
		advertisedGRPC = fmt.Sprintf("localhost:%s", grpcPort)
	}

	// 5. Handle Shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("Shutdown signal received...")
		cancel()
	}()

	// 6. Block Report Loop
	go func() {
		time.Sleep(2 * time.Second)

		log.Println("📦 Sending Initial Block Report...")
		if err := c.ScanAndReportChunks(ctx, cfg.StoragePath); err != nil {
			log.Printf("⚠️ Initial block report warning: %v", err)
		}

		ticker := time.NewTicker(1 * time.Minute) // More frequent for testing
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if err := c.ScanAndReportChunks(ctx, cfg.StoragePath); err != nil {
					log.Printf("⚠️ Periodic block report failed: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// 7. Start Heartbeat Loop
	c.StartHeartbeatLoop(ctx, advertisedHTTP, advertisedGRPC)
	log.Println("Agent has stopped.")
}

func getMacAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, ifaces := range interfaces {
		if ifaces.Flags&net.FlagLoopback != 0 || ifaces.Flags&net.FlagUp == 0 {
			continue
		}
		if ifaces.HardwareAddr.String() != "" {
			return ifaces.HardwareAddr.String(), nil
		}
	}
	return "", fmt.Errorf("no suitable MAC address found")
}

func getDefaultStoragePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "AppData", "Roaming", "CloudSync"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "CloudSync"), nil
	default:
		return filepath.Join(home, ".local", "share", "cloudsync"), nil
	}
}
