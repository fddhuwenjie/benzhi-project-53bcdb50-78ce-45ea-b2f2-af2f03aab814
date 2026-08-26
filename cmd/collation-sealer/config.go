package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

const defaultAddress = "127.0.0.1:19127"

type config struct {
	addr      string
	dataDir   string
	selfCheck bool
}

func parseConfig(args []string) (config, error) {
	defaultAddr := defaultAddress
	if !hasAddressArgument(args) {
		if portText := strings.TrimSpace(os.Getenv("PORT")); portText != "" {
			port, err := strconv.Atoi(portText)
			if err != nil || port < 1 || port > 65535 {
				return config{}, fmt.Errorf("PORT 必须是 1 至 65535 的端口号")
			}
			defaultAddr = net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		}
	}
	flags := flag.NewFlagSet("collation-sealer", flag.ContinueOnError)
	var cfg config
	flags.StringVar(&cfg.addr, "addr", defaultAddr, "HTTP 监听地址")
	flags.StringVar(&cfg.dataDir, "data-dir", "data", "持久化数据目录")
	flags.BoolVar(&cfg.selfCheck, "self-check", false, "执行真实 HTTP 闭环自检后退出")
	if err := flags.Parse(args); err != nil {
		return config{}, err
	}
	if flags.NArg() != 0 {
		return config{}, fmt.Errorf("存在无法识别的位置参数")
	}
	if err := validateAddress(cfg.addr); err != nil {
		return config{}, err
	}
	if strings.TrimSpace(cfg.dataDir) == "" {
		return config{}, fmt.Errorf("data-dir 不能为空")
	}
	return cfg, nil
}

func hasAddressArgument(args []string) bool {
	for i, arg := range args {
		if arg == "-addr" && i+1 < len(args) {
			return true
		}
		if strings.HasPrefix(arg, "-addr=") {
			return true
		}
	}
	return false
}

func validateAddress(addr string) error {
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("addr 必须采用 host:port 格式: %w", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("addr 端口必须位于 1 至 65535")
	}
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("addr 必须绑定回环地址")
	}
	return nil
}
