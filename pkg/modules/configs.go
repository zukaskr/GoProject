package modules

import "time"

// PostgreConfig 存储连接数据库所需的所有参数
type PostgreConfig struct {
	Host        string
	Port        string
	Username    string
	Password    string
	DBName      string
	SSLMode     string
	ExecTimeout time.Duration
}
