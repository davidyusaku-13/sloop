// Package config loads and validates Sloop's YAML configuration.
package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  Server             `yaml:"server"`
	Auth    Auth               `yaml:"auth"`
	Storage Storage            `yaml:"storage"`
	Cameras map[string]*Camera `yaml:"cameras"`
}

type Server struct {
	// Listen is the HTTP address. The default only accepts connections from
	// this machine.
	Listen string `yaml:"listen"`
	TLS    TLS    `yaml:"tls"`
}

type TLS struct {
	// Enabled serves HTTPS. By default it's on when Sloop listens beyond this
	// computer, and off on 127.0.0.1.
	Enabled *bool `yaml:"enabled"`
	// CertFile and KeyFile are your own certificate. Without them Sloop makes
	// a self-signed one in sloop-tls/.
	CertFile string `yaml:"cert_file"`
	KeyFile  string `yaml:"key_file"`
}

// TLSEnabled reports whether Sloop serves HTTPS.
func (s Server) TLSEnabled() bool {
	if s.TLS.Enabled != nil {
		return *s.TLS.Enabled
	}
	return !IsLoopback(s.Listen)
}

// IsLoopback reports whether a listen address only accepts connections from
// this computer.
func IsLoopback(listen string) bool {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

type Auth struct {
	// Enabled requires a login for the web UI and API. Defaults to true.
	Enabled *bool `yaml:"enabled"`
	// UsersFile stores users and password hashes. Defaults to sloop-users.json.
	UsersFile string `yaml:"users_file"`
}

func (a Auth) IsEnabled() bool { return a.Enabled == nil || *a.Enabled }

type Storage struct {
	Path string `yaml:"path"`
	// RetainDays deletes recordings older than this many days. 0 keeps
	// everything. Cameras can override it with record.retain_days.
	RetainDays int `yaml:"retain_days"`
	// MinFreeGB is the free space to keep on the disk. When free space drops
	// below it, the oldest recordings are deleted. Defaults to 5.
	MinFreeGB *float64 `yaml:"min_free_gb"`
	// MaxSizeGB caps all recordings together. 0 means no cap.
	MaxSizeGB float64 `yaml:"max_size_gb"`
}

const gib = 1 << 30

// MinFreeBytes returns min_free_gb in bytes.
func (s Storage) MinFreeBytes() uint64 { return uint64(*s.MinFreeGB * gib) }

// MaxSizeBytes returns max_size_gb in bytes, 0 for no cap.
func (s Storage) MaxSizeBytes() uint64 { return uint64(s.MaxSizeGB * gib) }

type Camera struct {
	Name   string `yaml:"-"`
	URL    string `yaml:"url"`
	Record Record `yaml:"record"`
	Live   Live   `yaml:"live"`
}

type Record struct {
	Enabled        *bool `yaml:"enabled"`
	SegmentSeconds int   `yaml:"segment_seconds"`
	Audio          bool  `yaml:"audio"`
	// RetainDays overrides storage.retain_days for this camera. 0 keeps everything.
	RetainDays *int `yaml:"retain_days"`
}

type Live struct {
	FPS   int `yaml:"fps"`
	Width int `yaml:"width"`
}

func (r Record) IsEnabled() bool { return r.Enabled == nil || *r.Enabled }

var cameraName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)

// Load reads the file at path, applies defaults and validates the result.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

func Parse(data []byte) (*Config, error) {
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	c.applyDefaults()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *Config) applyDefaults() {
	if c.Server.Listen == "" {
		c.Server.Listen = "127.0.0.1:5080"
	}
	if c.Auth.UsersFile == "" {
		c.Auth.UsersFile = "sloop-users.json"
	}
	if c.Storage.Path == "" {
		c.Storage.Path = "recordings"
	}
	if c.Storage.MinFreeGB == nil {
		defaultMinFree := 5.0
		c.Storage.MinFreeGB = &defaultMinFree
	}
	for name, cam := range c.Cameras {
		if cam == nil {
			cam = &Camera{}
			c.Cameras[name] = cam
		}
		cam.Name = name
		if cam.Record.SegmentSeconds == 0 {
			cam.Record.SegmentSeconds = 60
		}
		if cam.Live.FPS == 0 {
			cam.Live.FPS = 15
		}
		if cam.Live.Width == 0 {
			cam.Live.Width = 640
		}
	}
}

func (c *Config) validate() error {
	var errs []error
	if len(c.Cameras) == 0 {
		errs = append(errs, errors.New("no cameras configured"))
	}
	if (c.Server.TLS.CertFile == "") != (c.Server.TLS.KeyFile == "") {
		errs = append(errs, errors.New("server.tls: set both cert_file and key_file, or neither"))
	}
	if c.Storage.RetainDays < 0 {
		errs = append(errs, errors.New("storage.retain_days must be 0 or more"))
	}
	if *c.Storage.MinFreeGB < 0 || c.Storage.MaxSizeGB < 0 {
		errs = append(errs, errors.New("storage.min_free_gb and storage.max_size_gb must be 0 or more"))
	}
	for _, cam := range c.CameraList() {
		if !cameraName.MatchString(cam.Name) {
			errs = append(errs, fmt.Errorf("camera %q: name must be lowercase letters, digits, - or _", cam.Name))
		}
		if cam.URL == "" {
			errs = append(errs, fmt.Errorf("camera %q: url is required", cam.Name))
		}
		if d := cam.Record.RetainDays; d != nil && *d < 0 {
			errs = append(errs, fmt.Errorf("camera %q: record.retain_days must be 0 or more", cam.Name))
		}
		if cam.Record.SegmentSeconds < 5 {
			errs = append(errs, fmt.Errorf("camera %q: record.segment_seconds must be at least 5", cam.Name))
		}
		if cam.Live.FPS < 1 || cam.Live.FPS > 30 {
			errs = append(errs, fmt.Errorf("camera %q: live.fps must be between 1 and 30", cam.Name))
		}
		if cam.Live.Width < 160 {
			errs = append(errs, fmt.Errorf("camera %q: live.width must be at least 160", cam.Name))
		}
	}
	return errors.Join(errs...)
}

// CameraList returns the cameras sorted by name.
func (c *Config) CameraList() []*Camera {
	list := make([]*Camera, 0, len(c.Cameras))
	for _, cam := range c.Cameras {
		list = append(list, cam)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list
}

// CameraRetainDays returns the cameras that override storage.retain_days.
func (c *Config) CameraRetainDays() map[string]int {
	out := map[string]int{}
	for name, cam := range c.Cameras {
		if cam.Record.RetainDays != nil {
			out[name] = *cam.Record.RetainDays
		}
	}
	return out
}
