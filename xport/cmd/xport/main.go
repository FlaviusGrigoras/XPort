package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/anomalyco/xport/internal/client/tcp"
	"github.com/anomalyco/xport/internal/client/udp"
	xportserver "github.com/anomalyco/xport/internal/server"
)

var version = "dev"

var rootCmd = &cobra.Command{
	Use:     "xport",
	Short:   "XPort TCP tunneling tool",
	Version: version,
}

type TunnelClient interface {
	Connect(serverAddr string) error
	SetLocalService(addr string)
	Start(ctx context.Context) error
	AssignedPort() int
	Stop() error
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

		fmt.Printf("🚀 XPort Server is now LISTENING on port 9100\n")
		fmt.Printf("📡 Port Pool assigned: %d-%d\n", poolMin, poolMax)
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

		var client TunnelClient
		if protoStr == "udp" {
			client = &udp.Client{}
		} else if protoStr == "tcp" {
			client = &tcp.Client{}
		} else {
			return fmt.Errorf("unsupported protocol: %s", protoStr)
		}

		fmt.Print("Enter local port: ")
		input, _ = reader.ReadString('\n')
		localPort := strings.TrimSpace(input)
		if localPort == "" {
			return fmt.Errorf("local port required")
		}

		fmt.Print("Run in background? (y/N): ")
		input, _ = reader.ReadString('\n')
		bg := strings.ToLower(strings.TrimSpace(input)) == "y"

		if bg {
			execCmd := exec.Command(os.Args[0], "daemon", "client", serverIP, localPort, protoStr)
			detachProcess(execCmd)
			outPipe, err := execCmd.StdoutPipe()
			if err != nil {
				return err
			}
			if err := execCmd.Start(); err != nil {
				return fmt.Errorf("failed to start background process: %w", err)
			}

			os.WriteFile("/tmp/xport_client.pid", []byte(strconv.Itoa(execCmd.Process.Pid)), 0644)

			scanner := bufio.NewScanner(outPipe)
			for scanner.Scan() {
				line := scanner.Text()
				fmt.Println(line)
				if strings.Contains(line, "Tunnel established") || strings.Contains(line, "error") {
					break
				}
			}
			fmt.Println("\nClient is now running in the background!")
			fmt.Println("You can safely close this terminal. Run 'xport stop' to terminate it.")
			os.Exit(0)
			return nil
		}

		if err := client.Connect(fmt.Sprintf("%s:9100", serverIP)); err != nil {
			return err
		}
		client.SetLocalService(fmt.Sprintf("127.0.0.1:%s", localPort))
		if err := client.Start(ctx); err != nil {
			return fmt.Errorf("start client: %w", err)
		}

		fmt.Printf("\n✅ Tunnel established!\n")
		fmt.Printf("🌐 External: %s:%d\n", serverIP, client.AssignedPort())
		fmt.Printf("🏠 Local: 127.0.0.1:%s (%s)\n\n", localPort, strings.ToUpper(protoStr))
		fmt.Println("Press Ctrl+C to stop")
		waitForSignal()
		return client.Stop()
	},
}

var daemonCmd = &cobra.Command{
	Use:    "daemon",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 4 || args[0] != "client" {
			return nil
		}
		serverIP := args[1]
		localPort := args[2]
		protoStr := args[3]

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var client TunnelClient
		if protoStr == "udp" {
			client = &udp.Client{}
		} else {
			client = &tcp.Client{}
		}

		if err := client.Connect(fmt.Sprintf("%s:9100", serverIP)); err != nil {
			fmt.Println("error:", err)
			return err
		}

		client.SetLocalService(fmt.Sprintf("127.0.0.1:%s", localPort))
		if err := client.Start(ctx); err != nil {
			fmt.Println("error:", err)
			return err
		}

		fmt.Printf("✅ Tunnel established! External: %s:%d -> Local: 127.0.0.1:%s (%s)\n", serverIP, client.AssignedPort(), localPort, strings.ToUpper(protoStr))
		waitForSignal()
		return client.Stop()
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the background client",
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile("/tmp/xport_client.pid")
		if err != nil {
			fmt.Println("No background client is currently running.")
			return nil
		}
		pid, err := strconv.Atoi(string(data))
		if err != nil {
			return err
		}
		process, err := os.FindProcess(pid)
		if err != nil {
			fmt.Println("Process not found.")
			return nil
		}
		if err := process.Signal(syscall.SIGTERM); err != nil {
			fmt.Println("Failed to stop process:", err)
		} else {
			fmt.Println("Background client stopped successfully.")
		}
		os.Remove("/tmp/xport_client.pid")
		return nil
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
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(daemonCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
