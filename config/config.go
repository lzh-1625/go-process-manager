package config

import (
	"encoding/json"
	"log"
	"os"
	"path"
	"reflect"
	"strconv"

	"github.com/lzh-1625/go_process_manager/utils"
)

var CF = new(Configuration)

func init() {
	err := LoadConfig()
	if err == nil {
		// log.Println("config loaded from file")
		return
	}
	if err := ResetConfig(); err != nil {
		log.Println("load config default value failed, reset config failed")
		panic(err)
	}
	if err := DumpConfig(); err != nil {
		panic(err)
	}
	log.Println("config initialized successfully")
}

// Only float64, int, int64, bool, and string types are supported.
type Configuration struct {
	LogLevel                  string `default:"info"  describe:"log level [debug, info]"`
	Listen                    string `default:":8797" describe:"listen address"`
	StorgeType                string `default:"sqlite" describe:"storage engine [sqlite, es, bleve, victorialogs]"`
	EsUrl                     string `default:"" describe:"Elasticsearch URL"`
	EsIndex                   string `default:"server_log_v1" describe:"Elasticsearch index"`
	EsUsername                string `default:"" describe:"Elasticsearch username"`
	EsPassword                string `default:"" describe:"Elasticsearch password"`
	EsWindowLimit             bool   `default:"true" describe:"limit Elasticsearch pagination to 10,000 results"`
	VictoriaLogsUrl           string `default:"" describe:"VictoriaLogs URL"`
	VictoriaLogsUsername      string `default:"" describe:"VictoriaLogs username"`
	VictoriaLogsPassword      string `default:"" describe:"VictoriaLogs password"`
	ProcessRestartsLimit      int    `default:"2" describe:"process restart limit"`
	ProcessMsgCacheBufLimit   int    `default:"4096" describe:"PTY message cache limit (bytes)"`
	PerformanceInfoListLength int    `default:"30" describe:"performance history length"`
	PerformanceInfoInterval   int    `default:"60" describe:"performance collection interval (seconds)"`
	TerminalConnectTimeout    int    `default:"10" describe:"terminal connect timeout (minutes)"`
	UserPassWordMinLength     int    `default:"4" describe:"minimum user password length"`
	LogHandlerPoolSize        int    `default:"1" describe:"log handler worker count"`
	LogReportOptimization     bool   `default:"true" describe:"optimize log reporting (prevents truncation)"`
	PprofEnable               bool   `default:"true" describe:"enable pprof profiling"`
	KillWaitTime              int    `default:"5" describe:"kill signal wait time (seconds)"`
	TaskTimeout               int    `default:"60" describe:"task execution timeout (seconds)"`
	TokenExpirationTime       int64  `default:"720" describe:"token expiration time (hours)"`
	WsHealthCheckInterval     int    `default:"3" describe:"WebSocket health check interval (seconds)"`
	CgroupPeriod              int64  `default:"100000" describe:"cgroup CPU period (microseconds)"`
	CgroupSwapLimit           bool   `default:"false" describe:"limit cgroup swap"`
	CondWaitTime              int    `default:"30" describe:"long-poll wait time (seconds)"`
	EventStorageTime          int    `default:"30" describe:"event retention time (days)"`
	GZipEnable                bool   `default:"true" describe:"enable gzip compression"`
	StaticResourceCahce       bool   `default:"true" describe:"enable static resource caching"`
	ClusterToken              string `default:"" describe:"cluster register credential"`
	ClusterMasterAddr         string `default:"ws://:8797" describe:"cluster master url"`
	ClusterName               string `default:"" describe:"cluster node name"`

	SecretKey string `default:"-"`
	ConfigDir string `default:"-" json:"-"`
}

const configFileName = "config.json"

func LoadConfig() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Println("get user home dir failed", err)
		log.Println("use current dir as config dir")
		homeDir = "."
	}
	CF.ConfigDir = path.Join(homeDir, ".gpm")
	f, err := os.Open(path.Join(CF.ConfigDir, configFileName))
	if err != nil {
		return err
	}
	defer f.Close()
	err = json.NewDecoder(f).Decode(CF)
	if err != nil {
		return err
	}
	return nil
}

func DumpConfig() error {
	filePath := path.Join(CF.ConfigDir, configFileName)
	log.Println("config file path", filePath)
	if err := os.MkdirAll(path.Dir(filePath), 0755); err != nil {
		log.Println("create config file dir failed", err)
	}
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	b, _ := json.MarshalIndent(CF, "", "  ")
	_, err = f.Write(b)
	return err
}

func ResetConfig() error {
	typeElem := reflect.TypeFor[Configuration]()
	valueElem := reflect.ValueOf(CF).Elem()
	for i := 0; i < typeElem.NumField(); i++ {
		typeField := typeElem.Field(i)
		valueField := valueElem.Field(i)
		var err error
		defaultValue := typeField.Tag.Get("default")
		if defaultValue == "-" {
			continue
		}
		switch typeField.Type.Kind() {
		case reflect.String:
			valueField.SetString(defaultValue)
		case reflect.Bool:
			value, errV := strconv.ParseBool(defaultValue)
			err = errV
			if err == nil {
				valueField.SetBool(value)
			}
		case reflect.Float64:
			value, errV := strconv.ParseFloat(defaultValue, 64)
			err = errV
			if err == nil {
				valueField.SetFloat(value)
			}
		case reflect.Int64, reflect.Int:
			value, errV := strconv.ParseInt(defaultValue, 10, 64)
			err = errV
			if err == nil {
				valueField.SetInt(value)
			}
		default:
			continue
		}
		if err != nil {
			return err
		}
	}
	CF.SecretKey = utils.RandString(32)
	return nil
}
