package config

import (
	"fmt"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config Config结构体，方便后续读取配置使用
type Config struct {
	ServerConf   `mapstructure:"server"`
	DatabaseConf `mapstructure:"postgres"`
	JwtConf      `mapstructure:"jwt"`
	RedisConf    `mapstructure:"redis"`
}

// ServerConf 服务配置结构体
type ServerConf struct {
	Port int `mapstructure:"port"`
}

// DatabaseConf 数据库配置结构体
type DatabaseConf struct {
	Host           string `mapstructure:"host"`
	DbPassword     string `mapstructure:"password"`
	User           string `mapstructure:"user"`
	Dbname         string `mapstructure:"dbname"`
	Sslmode        string `mapstructure:"sslmode"`
	DbPort         int    `mapstructure:"port"`
	Maxidlecon     int    `mapstructure:"maxidlecon"`
	Maxopencon     int    `mapstructure:"maxopencon"`
	Conmaxlifetime int    `mapstructure:"maxlifetime"`
	Conmaxidtime   int    `mapstructure:"conmaxidtime"`
}

type RedisConf struct {
	Network        string `mapstructure:"network"`
	Username       string `mapstructure:"username"`
	Password       string `mapstructure:"password"`
	RedisPort      int    `mapstructure:"port"`
	Db             int    `mapstructure:"db"`
	Dialtimeout    int    `mapstructure:"dialtimeout"`
	Readtimeout    int    `mapstructure:"readtimeout"`
	Writetimeout   int    `mapstructure:"writetimeout"`
	Poolsize       int    `mapstructure:"poolsize"`
	Minidlecon     int    `mapstructure:"minidlecon"`
	Conmaxidletime int    `mapstructure:"conmaxidletime"`
	Maxretries     int    `mapstructure:"maxretries"`
}

// JwtConf jwt配置结构体
type JwtConf struct {
	Expire_hours int    `mapstructure:"expire_hours"`
	Secret       string `mapstructure:"secret"`
}

// 配置全局变量用于读取配置
var Cfg Config

func InitConf() error {
	// 1.加载.env文件到系统环境变量
	_ = godotenv.Load(".env")

	// 2.设置viper，读取config.yaml
	// 不带后缀的文件名
	viper.SetConfigName("config")
	// 文件类型
	viper.SetConfigType("yaml")
	// 文件路径，这里的.是运行命令的路径
	viper.AddConfigPath("./configs/")
	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {

		return err
	}

	// 3.开启环境变量自动覆盖
	viper.AutomaticEnv()
	// 将 config.yaml中的嵌套点号(database.password)
	// 映射成下划线(DATABASE_PASSWORD)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	// 配置反序列化绑定到结构体
	if err := viper.Unmarshal(&Cfg); err != nil {

		return err
	}

	fmt.Println(Cfg)
	// 配置热加载
	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("配置文件已更改:", e.Name)
		_ = viper.Unmarshal(&Cfg)
	})
	return nil
}
