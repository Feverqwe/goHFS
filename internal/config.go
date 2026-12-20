package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/natefinch/atomic"
)

const (
	IsSimplePtrn = 0
	IsExtraPtrn  = 1
)

type PrepPattern struct {
	patternType int
	pattern     string
	partCount   int
	isExclude   bool
}

type ExtAction struct {
	Name    string `json:"name" yaml:"name"`
	Url     string `json:"url" yaml:"url"`
	NewPage bool   `json:"newPage" yaml:"newPage"`
}

type Config struct {
	Port                 int                    `yaml:"port"`
	Address              string                 `yaml:"address"`
	Public               string                 `yaml:"public"`
	Name                 string                 `yaml:"name"`
	ExtHandle            map[string]string      `yaml:"extHandle"`
	ExtActions           map[string][]ExtAction `yaml:"extActions"`
	WritablePatterns     []string               `yaml:"writablePatterns"`
	Salt                 string                 `yaml:"salt"`
	Links                []*Link                `yaml:"links"`
	FfmpegPath           string                 `yaml:"ffmpegPath"`
	PreviewWorkers       int                    `yaml:"previewWorkers"`
	PreviewVideoExts     []string               `yaml:"previewVideoExts"`
	PreviewImageExts     []string               `yaml:"previewImageExts"`
	PreviewTtl           int64                  `yaml:"previewTtl"`
	prepWritablePatterns []PrepPattern
}

var APP_ID = "com.rndnm.gohfs"

func (s *Config) GetAddress() string {
	return net.JoinHostPort(s.host(), strconv.Itoa(s.Port))
}

func (s *Config) GetBrowserAddress() string {
	addr := s.host()
	ip := net.ParseIP(addr)
	if ip != nil && ip.IsUnspecified() && strings.Contains(addr, ":") {
		addr = "::1"
	} else if addr == "" || addr == "0.0.0.0" {
		addr = "127.0.0.1"
	}
	return (&url.URL{Scheme: "http", Host: net.JoinHostPort(addr, strconv.Itoa(s.Port))}).String()
}

func (s *Config) host() string {
	if strings.HasPrefix(s.Address, "[") && strings.HasSuffix(s.Address, "]") {
		return s.Address[1 : len(s.Address)-1]
	}
	return s.Address
}

func (s *Config) GetPublibPath(place string) (pub string, relPlace string) {
	pub = s.Public
	relPlace = place
	for _, l := range s.Links {
		p := l.Place
		if place == p || strings.HasPrefix(place, p+"/") {
			pub = l.Target
			relPlace = place[len(p):]
			break
		}
	}
	return
}

func (s *Config) GetPlaceOsPath(place string) (string, error) {
	pub, relPlace := s.GetPublibPath(place)
	return GetFullPath(pub, relPlace)
}

func (s *Config) IsWritable(targetPath string) bool {
	lowPath := strings.ToLower(targetPath)

	for _, p := range s.prepWritablePatterns {
		matchPath := lowPath
		if p.patternType == IsExtraPtrn {
			partCount := p.partCount
			pathParts := strings.SplitN(lowPath, "/", partCount+1)
			if len(pathParts) < partCount {
				continue
			}
			matchPath = strings.Join(pathParts[0:partCount], "/")
		}
		m, _ := filepath.Match(p.pattern, matchPath)
		if p.isExclude && m {
			return false
		}
		if m {
			return true
		}
	}
	return false
}

func PrepPatterns(patterns []string) []PrepPattern {
	result := []PrepPattern{}

	for _, rawPattern := range patterns {
		pattern := strings.ToLower(rawPattern)
		partCount := strings.Count(pattern, "/") + 1
		patternType := IsSimplePtrn
		isExclude := false
		if strings.HasSuffix(pattern, "**") {
			pattern = pattern[0 : len(pattern)-1]
			patternType = IsExtraPtrn
		}
		if strings.HasPrefix(pattern, "!") {
			pattern = pattern[1:]
			isExclude = true
		}
		np := PrepPattern{
			patternType: patternType,
			pattern:     pattern,
			partCount:   partCount,
			isExclude:   isExclude,
		}
		result = append(result, np)
	}

	return result
}

func getNewConfig() Config {
	var config = Config{
		ExtHandle:        make(map[string]string),
		ExtActions:       make(map[string][]ExtAction),
		WritablePatterns: make([]string, 0),
		Links:            make([]*Link, 0),
		FfmpegPath:       "ffmpeg",
		PreviewWorkers:   2,
		PreviewTtl:       7 * 24 * 3600,
		PreviewVideoExts: []string{".mp4", ".mov", ".mkv", ".avi", ".webm"},
		PreviewImageExts: []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"},
	}
	pwd := getProfilePath()
	config.Port = 80
	config.Public = pwd
	config.Name = "HFS"
	config.ExtHandle[".mov"] = "/~/www/player.html?url={url}"
	config.ExtHandle[".mp4"] = "/~/www/player.html?url={url}"
	config.ExtHandle[".aac"] = "/~/www/player.html?url={url}"
	config.ExtHandle[".mp3"] = "/~/www/player.html?url={url}"
	return config
}

func LoadConfig(createIfMissing bool) (Config, error) {
	config := getNewConfig()
	yamlPath := getConfigYamlPath()
	jsonPath := getConfigJsonPath()

	if data, err := os.ReadFile(yamlPath); err == nil {
		if err := yaml.Unmarshal(data, &config); err != nil {
			return Config{}, fmt.Errorf("load YAML config: %w", err)
		}
	} else if os.IsNotExist(err) {
		if jsonData, jsonErr := os.ReadFile(jsonPath); jsonErr == nil {
			if err := json.Unmarshal(jsonData, &config); err != nil {
				return Config{}, fmt.Errorf("load legacy JSON config: %w", err)
			}
			log.Println("Migrating legacy config.json to config.yaml...")
			if err := SaveConfig(config); err != nil {
				return Config{}, fmt.Errorf("migrate legacy config: %w", err)
			}
		} else if os.IsNotExist(jsonErr) && createIfMissing {
			if err := os.MkdirAll(getProfilePath(), 0750); err != nil {
				return Config{}, fmt.Errorf("create profile path: %w", err)
			}
			if err := SaveConfig(config); err != nil {
				return Config{}, fmt.Errorf("write new YAML config: %w", err)
			}
		} else {
			return Config{}, fmt.Errorf("read config: %w", jsonErr)
		}
	} else {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	if config.ExtHandle == nil {
		config.ExtHandle = make(map[string]string)
	}
	if config.ExtActions == nil {
		config.ExtActions = make(map[string][]ExtAction)
	}

	config.prepWritablePatterns = PrepPatterns(config.WritablePatterns)
	return config, nil
}

func SaveConfig(config Config) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}
	return atomic.WriteFile(getConfigYamlPath(), bytes.NewReader(data))
}

func getConfigYamlPath() string {
	place := getProfilePath()
	return filepath.Join(place, "config.yaml")
}

func getConfigJsonPath() string {
	place := getProfilePath()
	return filepath.Join(place, "config.json")
}

func getProfilePath() string {
	place := ""
	for _, e := range os.Environ() {
		pair := strings.SplitN(e, "=", 2)
		if pair[0] == "PROFILE_PLACE" {
			place = pair[1]
		}
	}
	if place == "" {
		place = getDefaultProfilePath()
	}
	return place
}

func getDefaultProfilePath() string {
	place := ""
	if runtime.GOOS == "windows" {
		pwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		place = pwd
	} else if runtime.GOOS == "darwin" {
		place = os.Getenv("HOME") + "/Library/Application Support/" + APP_ID
	} else {
		ex, err := os.Executable()
		if err != nil {
			panic(err)
		}
		place = filepath.Dir(ex)
	}
	return place
}

func GetLegacyStoragePath() string {
	place := getProfilePath()
	return filepath.Join(place, "storage.json")
}

func GetBoltStoragePath() string {
	place := getProfilePath()
	return filepath.Join(place, "storage.db")
}

func GetPreviewsPath() string {
	place := getProfilePath()
	return filepath.Join(place, "previews")
}
