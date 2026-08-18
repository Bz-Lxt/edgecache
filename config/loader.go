package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// LoadFile 把 KEY=VALUE 形式的文本配置读成 map，忽略空行与 # 注释。
// 用于把一个可选的 .env 风格文件叠加到命令行 / 环境变量之上。
func LoadFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := splitKV(line)
		if !ok {
			continue
		}
		out[strings.ToUpper(k)] = v
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// splitKV 在第一个等号处切开，去掉键两端空白，值保留原始大小写与空格。
func splitKV(line string) (string, string, bool) {
	i := strings.IndexByte(line, '=')
	if i <= 0 {
		return "", "", false
	}
	key := strings.TrimSpace(line[:i])
	if key == "" {
		return "", "", false
	}
	val := strings.TrimSpace(line[i+1:])
	val = strings.Trim(val, `"'`)
	return key, val, true
}

// Overlay 把一个 map 覆盖到 base 的零值字段上，键名沿用环境变量命名。
func Overlay(base Config, m map[string]string) Config {
	if v, ok := m[envPrefix()+"_DIR"]; ok && v != "" {
		base.Dir = v
	}
	if v, ok := m[envPrefix()+"_ADDR"]; ok && v != "" {
		base.Addr = v
	}
	if v, ok := m[envPrefix()+"_WEB"]; ok && v != "" {
		base.Web = v
	}
	if v, ok := m[envPrefix()+"_ORIGIN"]; ok && v != "" {
		base.Origin = v
	}
	if v, ok := m[envPrefix()+"_L1CAP"]; ok && v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			base.L1Cap = n
		}
	}
	if v, ok := m[envPrefix()+"_L2CAP"]; ok && v != "" {
		if n, err := parseInt64(v); err == nil && n > 0 {
			base.L2Cap = n
		}
	}
	return base
}

// Diff 列出两个配置之间不一致的字段名，用于运维页展示运行态与默认态的差异。
func Diff(a, b Config) []string {
	var out []string
	if a.Dir != b.Dir {
		out = append(out, "dir")
	}
	if a.Addr != b.Addr {
		out = append(out, "addr")
	}
	if a.Web != b.Web {
		out = append(out, "web")
	}
	if a.Origin != b.Origin {
		out = append(out, "origin")
	}
	if a.L1Cap != b.L1Cap {
		out = append(out, "l1cap")
	}
	if a.L2Cap != b.L2Cap {
		out = append(out, "l2cap")
	}
	return out
}

// Equal 判断两个配置是否完全一致。
func Equal(a, b Config) bool { return len(Diff(a, b)) == 0 }

// String 返回一行可读的配置摘要，供日志与运维页。
func (c Config) String() string {
	return fmt.Sprintf("dir=%s addr=%s web=%s origin=%s l1cap=%d l2cap=%d",
		c.Dir, c.Addr, c.Web, c.Origin, c.L1Cap, c.L2Cap)
}
