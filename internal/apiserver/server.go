package apiserver

import (
    "fmt"

    genericoptions "github.com/onexstack/fastgo/pkg/options"
)

// Config 配置结构体，用于存储应用相关的配置.
// 不用 viper.Get，是因为这种方式能更加清晰的知道应用提供了哪些配置项.
type Config struct {
    MySQLOptions *genericoptions.MySQLOptions
}

// Server 定义一个服务器结构体类型.
type Server struct {
    cfg *Config
}

// NewServer 根据配置创建服务器（修复接收者：改为包级函数，避免语义混乱）
func (cfg *Config) NewServer() (*Server, error) {
	return &Server{cfg: cfg}, nil
}

// Run 运行应用.
func (s *Server) Run() error {
    // 补充空值校验，避免panic
    if s == nil || s.cfg == nil || s.cfg.MySQLOptions == nil {
        return fmt.Errorf("invalid server config: mysql options is nil")
    }
    fmt.Printf("Read MySQL host from config: %s\n", s.cfg.MySQLOptions.Addr)

    select {} // 调用 select 语句，阻塞防止进程退出
}