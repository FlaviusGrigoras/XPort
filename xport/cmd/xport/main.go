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

		client := &tcp.Client{}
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

		fmt.Printf("Forwarding localhost:%s → server:%d\n", localPort, client.AssignedPort())
		fmt.Println("Press Ctrl+C to stop")
		waitForSignal()
		return client.Stop()
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop tunnel",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Not implemented")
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
	startCmd.AddCommand(startClientCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
