package config

import (
	"fmt"
	"os"
	"strings"
)

// Config 汇总命令行与环境变量两路来源的运行配置。
type Config struct {
	Dir    string
	Addr   string
	Web    string
	Origin string
	L1Cap  int
	L2Cap  int64
}

// FromEnv 用环境变量覆盖 base 中的零值字段。
func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	if v := os.Getenv(p + "_ORIGIN"); v != "" {
		base.Origin = v
	}
	if v := os.Getenv(p + "_L1CAP"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			base.L1Cap = n
		}
	}
	if v := os.Getenv(p + "_L2CAP"); v != "" {
		if n, err := parseInt64(v); err == nil && n > 0 {
			base.L2Cap = n
		}
	}
	return base
}

// Normalize 填充默认值并校验。
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if !strings.Contains(c.Addr, ":") {
		return c, fmt.Errorf("addr must include port")
	}
	if c.L1Cap <= 0 {
		c.L1Cap = 1024
	}
	if c.L2Cap <= 0 {
		c.L2Cap = 64 << 20
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("edgecache", "-", "_"))
}

func parseInt(s string) (int, error) {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return 0, err
	}
	return n, nil
}

func parseInt64(s string) (int64, error) {
	var n int64
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		return 0, err
	}
	return n, nil
}
