package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mysteryzzp/xddns/logger"
	"gopkg.in/yaml.v3"
)

type ConfigAli struct {
	Region    string   `yaml:"region"`
	KeyId     string   `yaml:"key_id"`
	KeySecret string   `yaml:"key_secret"`
	Domains   []string `yaml:"domains"`
}

type ConfigCloudFlare struct {
	Token   string   `yaml:"token"`
	Domains []string `yaml:"domains"`
}

type appConfig struct {
	Ali        ConfigAli        `yaml:"ali"`
	CloudFlare ConfigCloudFlare `yaml:"cloudflare"`
}

var Config *appConfig

func findConfigFile(file string) string {
	if file != "" {
		return file
	}

	// 查找工作目录
	name := "xddns-config.yaml"
	fi, e := os.Stat(name)
	if e == nil && fi != nil && !fi.IsDir() {
		return name
	}

	// 查找exe目录
	dir, e := os.Executable()
	if e != nil {
		return name
	}
	file = filepath.Join(filepath.Dir(dir), name)
	return file
}

func Init(file string) error {
	file = findConfigFile(file)
	cfg := &appConfig{}
	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("open config %s: %w", file, err)
	}
	defer f.Close()
	if err := yaml.NewDecoder(f).Decode(cfg); err != nil {
		return fmt.Errorf("decode config %s: %w", file, err)
	}
	Config = cfg
	logger.Debugf("config loaded from %s (ali=%v, cloudflare=%v)", file, Config.Ali.KeyId != "", Config.CloudFlare.Token != "")
	return nil
}
