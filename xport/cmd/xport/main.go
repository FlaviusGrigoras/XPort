package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/anomalyco/xport/internal/client/tcp"
	"github.com/anomalyco/xport/internal/client/udp"
	xportserver "github.com/anomalyco/xport/internal/server"
)

var rootCmd = &cobra.Command{
	Use:   "xport",
	Short: "XPort TCP tunneling tool",
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start tunnel server or client",
}

var startServerCmd = &cobra.Command{
	Use:   "server",
	Short: "Start handshake server on port 9100",
	RunE: func(cmd *cobra.Command, args []string) error {
		poolMin, _ := cmd.Flags().GetInt("pool-min")
		poolMax, _ := cmd.Flags().GetInt("pool-max")
		pool := xportserver.NewPortPool(poolMin, poolMax)
		handshakeServer := xportserver.NewHandshakeServer(pool)

		if err := handshakeServer.Start(":9100"); err != nil {
			return fmt.Errorf("start server: %w", err)
		}

		fmt.Printf("Server started on port 9100, pool %d-%d\n", poolMin, poolMax)
		waitForSignal()
		handshakeServer.Stop()
		return nil
	},
}

var startClientCmd = &cobra.Command{
	Use:   "client",
	Short: "Connect to server and forward local ports",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter server IP: ")
		input, _ := reader.ReadString('\n')
		serverIP := strings.TrimSpace(input)
		if serverIP == "" {
			return fmt.Errorf("server IP required")
		}

		protoStr, _ := cmd.Flags().GetString("proto")
		protoStr = strings.ToLower(strings.TrimSpace(protoStr))

		type TunnelClient interface {
			Connect(serverAddr string) error
			SetLocalService(addr string)
			Start(ctx context.Context) error
			AssignedPort() int
			Stop() error
		}

		var client TunnelClient
		if protoStr == "udp" {
			client = &udp.Client{}
		} else if protoStr == "tcp" {
			client = &tcp.Client{}
		} else {
			return fmt.Errorf("unsupported protocol: %s", protoStr)
		}

		if err := client.Connect(fmt.Sprintf("%s:9100", serverIP)); err != nil {
			return err
		}

		fmt.Print("How many ports to forward? ")
		input, _ = reader.ReadString('\n')
		numPorts, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || numPorts <= 0 {
			return fmt.Errorf("invalid number")
		}

		fmt.Print("Enter local port: ")
		input, _ = reader.ReadString('\n')
		localPort := strings.TrimSpace(input)
		if localPort == "" {
			return fmt.Errorf("local port required")
		}

		client.SetLocalService(fmt.Sprintf("127.0.0.1:%s", localPort))

		if err := client.Start(ctx); err != nil {
			return fmt.Errorf("start client: %w", err)
		}

		fmt.Printf("Forwarding %s localhost:%s → server:%d\n", strings.ToUpper(protoStr), localPort, client.AssignedPort())
		fmt.Println("Press Ctrl+C to stop")
		waitForSignal()
		return client.Stop()
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show active connections",
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile("/tmp/xport.status")
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No active server running or no connections.")
				return nil
			}
			return fmt.Errorf("read status: %w", err)
		}
		str := string(data)
		if strings.TrimSpace(str) == "" {
			fmt.Println("Server running, 0 active connections.")
		} else {
			fmt.Println("Active Connections:")
			fmt.Print(str)
		}
		return nil
	},
}

func waitForSignal() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
}

func init() {
	startServerCmd.Flags().Int("pool-min", 8000, "Pool start port")
	startServerCmd.Flags().Int("pool-max", 8009, "Pool end port")

	startCmd.AddCommand(startServerCmd)
	startClientCmd.Flags().StringP("proto", "p", "tcp", "Protocol to tunnel (tcp or udp)")
	startCmd.AddCommand(startClientCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(statusCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
