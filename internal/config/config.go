// Package config loads and validates Sloop's YAML configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  Server             `yaml:"server"`
	Storage Storage            `yaml:"storage"`
	Cameras map[string]*Camera `yaml:"cameras"`
}

type Server struct {
	// Listen is the HTTP address. The default only accepts connections from
	// this machine, because Sloop has no authentication yet.
	Listen string `yaml:"listen"`
}

type Storage struct {
	Path string `yaml:"path"`
	// RetainDays deletes recordings older than this many days. 0 keeps everything.
	RetainDays int `yaml:"retain_days"`
}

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
	if c.Storage.Path == "" {
		c.Storage.Path = "recordings"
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
			cam.Live.FPS = 5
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
	if c.Storage.RetainDays < 0 {
		errs = append(errs, errors.New("storage.retain_days must be 0 or more"))
	}
	for _, cam := range c.CameraList() {
		if !cameraName.MatchString(cam.Name) {
			errs = append(errs, fmt.Errorf("camera %q: name must be lowercase letters, digits, - or _", cam.Name))
		}
		if cam.URL == "" {
			errs = append(errs, fmt.Errorf("camera %q: url is required", cam.Name))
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
