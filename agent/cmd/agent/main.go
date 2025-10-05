package main

import (
	"context"
	"errors"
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
	"github.com/c2h5oh/datasize"
	"github.com/shirou/gopsutil/v3/host"
)

func main() {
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

// getMacAddress finds a stable, non-loopback MAC address for the machine.
func getMacAddress() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		if iface.HardwareAddr.String() != "" {
			return iface.HardwareAddr.String(), nil
		}
	}
	return "", fmt.Errorf("no suitable MAC address found")
}

// getDefaultStoragePath determines a safe, conventional storage path based on the OS.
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
	case "linux":
		return filepath.Join(home, ".local", "share", "cloudsync"), nil
	default:
		return filepath.Join(home, ".cloudsync_storage"), nil
	}
}

// handleInteractiveRegister guides the user through the registration process.
func handleInteractiveRegister(masterAddr string) {
	// --- LOCAL CONFIG CHECK (Layer 1) ---
	// First, check if a configuration file already exists for a fast exit.
	if cfg, err := config.LoadConfig(); err == nil {
		log.Printf("An existing configuration was found for Agent ID: %s", cfg.AgentID)
		log.Println("This machine is already registered.")
		log.Println("To start the agent, please run: ./cloudsync-agent start")
		os.Exit(0) // Exit gracefully.
	}

	// --- MAC ADDRESS IDENTIFIER (Layer 2) ---
	// If local config is gone, use MAC address for server-side check.
	macAddress, err := getMacAddress()
	if err != nil {
		log.Fatalf("Could not determine machine's MAC address: %v. Cannot proceed.", err)
	}
	log.Printf("Using machine identifier: %s", macAddress)

	defaultPath, err := getDefaultStoragePath()
	if err != nil {
		log.Printf("Warning: could not determine a default storage path: %v", err)
	}

	answers := struct {
		StoragePath string
		StorageSize string
	}{}

	qs := []*survey.Question{
		{
			Name: "StoragePath",
			Prompt: &survey.Input{
				Message: "Please specify the directory for CloudSync files:",
				Default: defaultPath,
			},
			Validate: survey.Required,
		},
		{
			Name:   "StorageSize",
			Prompt: &survey.Input{Message: "How much storage would you like to offer? (e.g., 50GB, 1TB)"},
			Validate: func(val interface{}) error {
				var v datasize.ByteSize
				if err := v.UnmarshalText([]byte(val.(string))); err != nil {
					return errors.New("invalid size format (e.g., 50GB, 1TB)")
				}
				return nil
			},
		},
	}

	if err := survey.Ask(qs, &answers); err != nil {
		log.Fatalf("Registration cancelled: %v", err)
	}

	if _, err := os.Stat(answers.StoragePath); os.IsNotExist(err) {
		confirmCreate := false
		prompt := &survey.Confirm{Message: fmt.Sprintf("Directory %s does not exist. Create it?", answers.StoragePath)}
		survey.AskOne(prompt, &confirmCreate)
		if !confirmCreate {
			log.Fatal("Registration cancelled.")
		}
		if err := os.MkdirAll(answers.StoragePath, 0755); err != nil {
			log.Fatalf("Could not create storage directory: %v", err)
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

	if err := c.Register(ctx, uint64(storageBytes.Bytes()), answers.StoragePath, uptime, macAddress); err != nil {
		log.Fatalf("Registration failed: %v", err)
	}

	log.Println("\n✔ Registration successful!")
	log.Println("To start sharing storage, run: ./cloudsync-agent start")
}

// handleStart loads the configuration and runs the agent's main service loop.
func handleStart() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Could not load agent config: %v. Please run 'register' first.", err)
	}

	c, err := client.New(cfg, cfg.MasterURL)
	if err != nil {
		log.Fatalf("Failed to create gRPC client: %v", err)
	}
	defer c.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("Shutdown signal received, stopping agent...")
		cancel()
	}()

	c.StartHeartbeatLoop(ctx)
	log.Println("Agent has stopped.")
}
