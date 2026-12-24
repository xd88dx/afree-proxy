package main

import (
	"afree-proxy/internal/app"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func main() {
	loginMode := flag.Bool("login", false, "Run OAuth device login flow and add account to pool")
	host := flag.String("host", "0.0.0.0", "Listen host (0.0.0.0 allows LAN access)")
	port := flag.Int("port", 3457, "Proxy server port")
	addAccount := flag.Bool("add-account", false, "Add a new account via OAuth to the pool")
	showList := flag.Bool("list", false, "List all accounts in the pool")
	startMode := flag.Bool("start", false, "Build, start proxy, and open admin panel in browser")
	flag.Parse()

	// 配置优先级：显式 flag > 环境变量 > 内置默认值。
	// PORT 环境变量仅在未显式传 -port 时生效。
	explicit := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	if !explicit["port"] {
		if p, err := strconv.Atoi(strings.TrimSpace(os.Getenv("PORT"))); err == nil && p > 0 && p < 65536 {
			*port = p
		}
	}

	if *startMode {
		buildAndStart(*host, *port)
		return
	}

	if *loginMode || *addAccount {
		acc, err := app.AddAccountFromDeviceAuth()
		if err != nil {
			log.Fatalf("Login failed: %v", err)
		}
		fmt.Printf("Account added to pool successfully!\n")
		fmt.Printf("  Account ID: %s\n", acc.AccountID)
		fmt.Printf("  Status:     %s\n", app.AccountStatus(acc))
		fmt.Println("\nRun without flags to start the proxy with account rotation.")
		return
	}

	if *showList {
		accounts := app.ListAccounts()
		if len(accounts) == 0 {
			fmt.Println("No accounts in pool. Use --add-account to add one.")
			return
		}
		fmt.Printf("\n=== Account Pool (%d accounts) ===\n\n", len(accounts))
		for i, a := range accounts {
			fmt.Printf("  %d. [%s] %s (status: %s, used: %d, tokens: %d today / %d total)\n",
				i+1, a.AccountID, a.Nickname, a.Status, a.UsageCount, a.TokensToday, a.TokensTotal)
		}
		fmt.Println()
		return
	}

	if err := app.StartProxy(*host, *port); err != nil {
		log.Fatalf("Proxy failed: %v", err)
	}
}

func buildAndStart(host string, port int) {
	exe := "afree-proxy.exe"
	if runtime.GOOS != "windows" {
		exe = "./afree-proxy"
	}

	fmt.Println("Building proxy...")
	cmd := exec.Command("go", "build", "-o", exe, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("Build failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Build complete.")

	// 是否已在运行以 /health 为准：端口被别的程序占用、或同名进程
	// 存在，都不等于 afree-proxy 在服务。
	if proxyHealthy(port) {
		fmt.Println("Proxy is already running.")
	} else {
		fmt.Println("Starting proxy...")
		startCmd := exec.Command(exe, "-host", host, "-port", fmt.Sprintf("%d", port))
		startCmd.Stdout = os.Stdout
		startCmd.Stderr = os.Stderr
		if err := startCmd.Start(); err != nil {
			fmt.Printf("Start failed: %v\n", err)
			os.Exit(1)
		}
		// 等健康检查通过才宣称启动成功：子进程可能因 fail-closed
		// （非环回无密钥）或端口占用立即退出，固定 sleep 后报成功
		// 只会把用户送到一个打不开的面板地址。
		exited := make(chan error, 1)
		go func() { exited <- startCmd.Wait() }()
		deadline := time.Now().Add(15 * time.Second)
		for !proxyHealthy(port) {
			select {
			case err := <-exited:
				fmt.Printf("Proxy exited before becoming healthy: %v\n", err)
				os.Exit(1)
			default:
			}
			if time.Now().After(deadline) {
				fmt.Println("Proxy did not become healthy within 15s; check the log output above.")
				os.Exit(1)
			}
			time.Sleep(200 * time.Millisecond)
		}
		fmt.Println("Proxy started.")
	}

	url := fmt.Sprintf("http://127.0.0.1:%d/admin/", port)
	fmt.Printf("\nAdmin panel: %s\n", url)

	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	default:
		exec.Command("xdg-open", url).Start()
	}
}

// proxyHealthy 探活本机网关 /health。
func proxyHealthy(port int) bool {
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/health", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
