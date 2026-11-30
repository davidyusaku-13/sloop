// Package config loads and validates Sloop's YAML configuration.
package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/davidyusaku-13/sloop/internal/detect"
)

type Config struct {
	Server   Server             `yaml:"server"`
	Auth     Auth               `yaml:"auth"`
	Storage  Storage            `yaml:"storage"`
	Detector Detector           `yaml:"detector"`
	Cameras  map[string]*Camera `yaml:"cameras"`
}

// Detector configures the object detection model, shared by all cameras.
type Detector struct {
	// Model is the YOLOX ONNX model. The default, models/yolox_nano.onnx,
	// is downloaded on first use when missing.
	Model string `yaml:"model"`
	// InputSize is the model's square input size in pixels.
	InputSize int `yaml:"input_size"`
	// Runtime is the ONNX Runtime library. Empty looks next to sloop, then
	// in lib/ (where "sloop fetch" puts it).
	Runtime string `yaml:"runtime"`
	// Threads is how many CPU threads one detection may use.
	Threads int `yaml:"threads"`
}

// DefaultModel is the model path Sloop downloads when it's missing.
const DefaultModel = "models/yolox_nano.onnx"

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
	// ContinuousDays deletes recordings without motion once they're this many
	// days old (0.5 is 12 hours), while those with motion stay until
	// retain_days. 0, the default, keeps everything until retain_days.
	// Cameras can override it with record.continuous_days. Like Frigate's
	// record.continuous.days next to record.motion.days.
	ContinuousDays float64 `yaml:"continuous_days"`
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
	Motion Motion `yaml:"motion"`
	Detect Detect `yaml:"detect"`
	// Zones are areas tracked objects can enter, by name, in Frigate's
	// format.
	Zones map[string]*Zone `yaml:"zones"`
	// Review sorts tracked objects into alerts and detections.
	Review Review `yaml:"review"`
}

// Review sorts a camera's tracked objects into review items, in Frigate's
// format: alerts are the ones worth a look, detections the rest.
type Review struct {
	Alerts     ReviewLevel `yaml:"alerts"`
	Detections ReviewLevel `yaml:"detections"`
}

// ReviewLevel is the rule for alerts or for detections.
type ReviewLevel struct {
	Enabled *bool `yaml:"enabled"`
	// Labels count for this level. Alerts default to person and car;
	// detections to every label.
	Labels Labels `yaml:"labels"`
	// RequiredZones, when set, means an object counts only while it's in
	// one of these zones.
	RequiredZones Labels `yaml:"required_zones"`
	// CutoffTime ends an item this many seconds after its last activity:
	// 40 for alerts and 30 for detections by default.
	CutoffTime int `yaml:"cutoff_time"`
}

func (l ReviewLevel) IsEnabled() bool { return l.Enabled == nil || *l.Enabled }

// Zone is an area of the frame. An object is in it when the bottom center
// of its box, where a person's feet are, is inside the polygon.
type Zone struct {
	FriendlyName string `yaml:"friendly_name"`
	Enabled      *bool  `yaml:"enabled"`
	// Coordinates is one polygon, as "x1,y1,x2,y2,..." or, like Frigate, a
	// list of "x,y" points, each value a share of the frame (0 to 1).
	Coordinates ZonePolygon `yaml:"coordinates"`
	// Objects limits the zone to these labels; empty means all of
	// detect.objects. YAML may give one label or a list.
	Objects Labels `yaml:"objects"`
	// Inertia is how many frames an object must be in the zone before it
	// counts as entered.
	Inertia int `yaml:"inertia"`
	// LoiteringTime is how many seconds an object must stay in the zone
	// before it counts as entered; 0 counts it right away.
	LoiteringTime int `yaml:"loitering_time"`
}

func (z Zone) IsEnabled() bool { return z.Enabled == nil || *z.Enabled }

// ZonePolygon is a zone's polygon.
type ZonePolygon []Point

func (p *ZonePolygon) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if n.Kind == yaml.SequenceNode {
		var points []string
		if err := n.Decode(&points); err != nil {
			return err
		}
		s = strings.Join(points, ",")
	} else if err := n.Decode(&s); err != nil {
		return err
	}
	poly, err := ParsePolygon(s)
	if err != nil {
		return fmt.Errorf("line %d: %w", n.Line, err)
	}
	*p = poly
	return nil
}

// Labels is a list of labels, read from one string or a list.
type Labels []string

func (l *Labels) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		return n.Decode((*[]string)(l))
	}
	var one string
	if err := n.Decode(&one); err != nil {
		return err
	}
	*l = nil
	for _, s := range strings.Split(one, ",") {
		if s = strings.TrimSpace(s); s != "" {
			*l = append(*l, s)
		}
	}
	return nil
}

// Detect configures object detection for a camera. It runs on the live
// preview while there's motion.
type Detect struct {
	Enabled *bool `yaml:"enabled"`
	// FPS is how many frames per second are checked while there's motion.
	FPS int `yaml:"fps"`
	// Objects lists the labels to report, like Frigate's objects.track.
	Objects []string `yaml:"objects"`
	// MinScore is the lowest model score (0 to 1) that counts.
	MinScore float64 `yaml:"min_score"`
	// OffDelay is how many seconds after an object was last seen it counts
	// as gone.
	OffDelay int `yaml:"off_delay"`
	// Filters limit detections per label, like Frigate's objects.filters.
	Filters map[string]ObjectFilter `yaml:"filters"`
}

// ObjectFilter is one label's filter. Areas are shares of the frame, so
// 0.01 is 1%: Frigate's float form. Zero means no limit.
type ObjectFilter struct {
	// MinScore replaces detect.min_score for the label.
	MinScore float64 `yaml:"min_score"`
	MinArea  float64 `yaml:"min_area"`
	MaxArea  float64 `yaml:"max_area"`
}

func (d Detect) IsEnabled() bool { return d.Enabled == nil || *d.Enabled }

// Motion configures motion detection, ported from Frigate's
// ImprovedMotionDetector. The defaults are Frigate's.
type Motion struct {
	Enabled *bool `yaml:"enabled"`
	// FPS is how many preview frames per second are checked.
	FPS int `yaml:"fps"`
	// Threshold is how much a pixel must change (1-255) to count.
	Threshold int `yaml:"threshold"`
	// ContourArea is the smallest changed area, in pixels of the scaled-down
	// frame, that counts as motion.
	ContourArea int `yaml:"contour_area"`
	// FrameHeight is the height frames are scaled down to before checking.
	FrameHeight int `yaml:"frame_height"`
	// FrameAlpha is how fast the background adapts to slow changes.
	FrameAlpha float64 `yaml:"frame_alpha"`
	// LightningThreshold is the share of the frame that, changed at once,
	// counts as a light change (lights, clouds, night mode) rather than motion.
	LightningThreshold float64 `yaml:"lightning_threshold"`
	ImproveContrast    *bool   `yaml:"improve_contrast"`
	// OffDelay is how many seconds without motion end a motion period.
	OffDelay int `yaml:"off_delay"`
	// Mask hides areas from motion detection, by name, in Frigate's format.
	Mask map[string]*MotionMask `yaml:"mask"`
}

// MotionMask is one named mask: one or more polygons in which motion is
// ignored.
type MotionMask struct {
	FriendlyName string `yaml:"friendly_name"`
	Enabled      *bool  `yaml:"enabled"`
	// Coordinates are polygons as "x1,y1,x2,y2,..." strings, each value a
	// share of the frame's width or height (0 to 1), like Frigate's. YAML
	// may give one string or a list of them.
	Coordinates Polygons `yaml:"coordinates"`
}

func (m MotionMask) IsEnabled() bool { return m.Enabled == nil || *m.Enabled }

// Point is a position as a share of the frame's width and height.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Polygons is a list of polygons, read from one coordinates string or a list.
type Polygons [][]Point

func (p *Polygons) UnmarshalYAML(n *yaml.Node) error {
	var list []string
	if n.Kind == yaml.SequenceNode {
		if err := n.Decode(&list); err != nil {
			return err
		}
	} else {
		var one string
		if err := n.Decode(&one); err != nil {
			return err
		}
		list = []string{one}
	}
	*p = nil
	for _, s := range list {
		poly, err := ParsePolygon(s)
		if err != nil {
			return fmt.Errorf("line %d: %w", n.Line, err)
		}
		*p = append(*p, poly)
	}
	return nil
}

// ParsePolygon reads "x1,y1,x2,y2,..." with at least three points, each
// value from 0 to 1.
func ParsePolygon(s string) ([]Point, error) {
	fields := strings.Split(s, ",")
	if len(fields)%2 != 0 || len(fields) < 6 {
		return nil, fmt.Errorf("coordinates %q: need x,y pairs for at least 3 points", s)
	}
	poly := make([]Point, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		x, err1 := strconv.ParseFloat(strings.TrimSpace(fields[i]), 64)
		y, err2 := strconv.ParseFloat(strings.TrimSpace(fields[i+1]), 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("coordinates %q: %q,%q isn't a number pair", s, fields[i], fields[i+1])
		}
		if x < 0 || x > 1 || y < 0 || y > 1 {
			return nil, fmt.Errorf("coordinates %q: values must be from 0 to 1 (shares of the frame), got %g,%g", s, x, y)
		}
		poly = append(poly, Point{x, y})
	}
	return poly, nil
}

// ActiveMasks returns the polygons of the enabled masks.
func (m Motion) ActiveMasks() [][]Point {
	var out [][]Point
	for _, name := range sortedKeys(m.Mask) {
		if mk := m.Mask[name]; mk != nil && mk.IsEnabled() {
			out = append(out, mk.Coordinates...)
		}
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (m Motion) IsEnabled() bool        { return m.Enabled == nil || *m.Enabled }
func (m Motion) ImprovesContrast() bool { return m.ImproveContrast == nil || *m.ImproveContrast }

type Record struct {
	Enabled        *bool `yaml:"enabled"`
	SegmentSeconds int   `yaml:"segment_seconds"`
	Audio          bool  `yaml:"audio"`
	// RetainDays overrides storage.retain_days for this camera. 0 keeps everything.
	RetainDays *int `yaml:"retain_days"`
	// ContinuousDays overrides storage.continuous_days for this camera.
	ContinuousDays *float64 `yaml:"continuous_days"`
	// Alerts and Detections keep the recordings around review items longer
	// than retain_days, in Frigate's format.
	Alerts     EventRecord `yaml:"alerts"`
	Detections EventRecord `yaml:"detections"`
}

// EventRecord is how long the recordings around one kind of review item
// (alerts or detections) are kept. Defaults are Frigate's: 5 seconds before
// and after, for 10 days, segments with motion only.
type EventRecord struct {
	// PreCapture and PostCapture widen the item by this many seconds.
	PreCapture  *int `yaml:"pre_capture"`
	PostCapture *int `yaml:"post_capture"`
	Retain      struct {
		// Days to keep the item and its recordings; 0 keeps them only
		// while it's in progress.
		Days *float64 `yaml:"days"`
		// Mode is which of its segments are kept: all, motion (with motion
		// or objects), or active_objects (with objects).
		Mode string `yaml:"mode"`
	} `yaml:"retain"`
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
	if c.Detector.Model == "" {
		c.Detector.Model = DefaultModel
	}
	if c.Detector.InputSize == 0 {
		c.Detector.InputSize = 416
	}
	if c.Detector.Threads == 0 {
		c.Detector.Threads = 2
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
		m := &cam.Motion
		if m.FPS == 0 {
			m.FPS = 5
		}
		if m.Threshold == 0 {
			m.Threshold = 30
		}
		if m.ContourArea == 0 {
			m.ContourArea = 10
		}
		if m.FrameHeight == 0 {
			m.FrameHeight = 100
		}
		if m.FrameAlpha == 0 {
			m.FrameAlpha = 0.01
		}
		if m.LightningThreshold == 0 {
			m.LightningThreshold = 0.8
		}
		if m.OffDelay == 0 {
			m.OffDelay = 30
		}
		d := &cam.Detect
		if d.FPS == 0 {
			d.FPS = 5
		}
		if d.Objects == nil {
			d.Objects = []string{"person"}
		}
		if d.MinScore == 0 {
			d.MinScore = 0.6
		}
		if d.OffDelay == 0 {
			d.OffDelay = 10
		}
		for _, z := range cam.Zones {
			if z != nil && z.Inertia == 0 {
				z.Inertia = 3 // Frigate's default
			}
		}
		for _, e := range []*EventRecord{&cam.Record.Alerts, &cam.Record.Detections} {
			if e.PreCapture == nil {
				e.PreCapture = new(int)
				*e.PreCapture = 5
			}
			if e.PostCapture == nil {
				e.PostCapture = new(int)
				*e.PostCapture = 5
			}
			if e.Retain.Days == nil {
				e.Retain.Days = new(float64)
				*e.Retain.Days = 10
			}
			if e.Retain.Mode == "" {
				e.Retain.Mode = "motion"
			}
		}
		r := &cam.Review
		if r.Alerts.Labels == nil {
			r.Alerts.Labels = []string{"person", "car"}
		}
		if r.Alerts.CutoffTime == 0 {
			r.Alerts.CutoffTime = 40
		}
		if r.Detections.CutoffTime == 0 {
			r.Detections.CutoffTime = 30
		}
	}
}

// DetectsObjects reports whether any camera has object detection on.
func (c *Config) DetectsObjects() bool {
	for _, cam := range c.Cameras {
		if cam.Detect.IsEnabled() && cam.Motion.IsEnabled() {
			return true
		}
	}
	return false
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
	if c.Storage.ContinuousDays < 0 {
		errs = append(errs, errors.New("storage.continuous_days must be 0 or more"))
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
		if d := cam.Record.ContinuousDays; d != nil {
			switch {
			case *d < 0:
				errs = append(errs, fmt.Errorf("camera %q: record.continuous_days must be 0 or more", cam.Name))
			case *d > 0 && !cam.Motion.IsEnabled():
				errs = append(errs, fmt.Errorf("camera %q: record.continuous_days needs motion detection, which is off (motion.enabled: false)", cam.Name))
			}
		}
		if cont, retain := c.continuousDays(cam), c.retainDays(cam); cont > 0 && retain > 0 && cont > float64(retain) {
			errs = append(errs, fmt.Errorf("camera %q: continuous_days (%g) is longer than retain_days (%d), so it would never apply", cam.Name, cont, retain))
		}
		for i, e := range []EventRecord{cam.Record.Alerts, cam.Record.Detections} {
			at := fmt.Sprintf("camera %q: record.%s", cam.Name, []string{"alerts", "detections"}[i])
			switch {
			case *e.PreCapture < 0 || *e.PreCapture > 60:
				errs = append(errs, fmt.Errorf("%s.pre_capture must be between 0 and 60 seconds", at))
			case *e.PostCapture < 0 || *e.PostCapture > 300:
				errs = append(errs, fmt.Errorf("%s.post_capture must be between 0 and 300 seconds", at))
			case *e.Retain.Days < 0:
				errs = append(errs, fmt.Errorf("%s.retain.days must be 0 or more", at))
			case !slices.Contains([]string{"all", "motion", "active_objects"}, e.Retain.Mode):
				errs = append(errs, fmt.Errorf("%s.retain.mode must be all, motion or active_objects, not %q", at, e.Retain.Mode))
			}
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
		m := cam.Motion
		switch {
		case m.FPS < 1 || m.FPS > cam.Live.FPS:
			errs = append(errs, fmt.Errorf("camera %q: motion.fps must be between 1 and live.fps (%d)", cam.Name, cam.Live.FPS))
		case m.Threshold < 1 || m.Threshold > 255:
			errs = append(errs, fmt.Errorf("camera %q: motion.threshold must be between 1 and 255", cam.Name))
		case m.ContourArea < 1:
			errs = append(errs, fmt.Errorf("camera %q: motion.contour_area must be at least 1", cam.Name))
		case m.FrameHeight < 20 || m.FrameHeight > 720:
			errs = append(errs, fmt.Errorf("camera %q: motion.frame_height must be between 20 and 720", cam.Name))
		case m.FrameAlpha <= 0 || m.FrameAlpha >= 1:
			errs = append(errs, fmt.Errorf("camera %q: motion.frame_alpha must be between 0 and 1", cam.Name))
		case m.LightningThreshold <= 0 || m.LightningThreshold > 1:
			errs = append(errs, fmt.Errorf("camera %q: motion.lightning_threshold must be between 0 and 1", cam.Name))
		case m.OffDelay < 1:
			errs = append(errs, fmt.Errorf("camera %q: motion.off_delay must be at least 1 second", cam.Name))
		}
		if d := cam.Detect; d.IsEnabled() {
			switch {
			case d.FPS < 1 || d.FPS > cam.Live.FPS:
				errs = append(errs, fmt.Errorf("camera %q: detect.fps must be between 1 and live.fps (%d)", cam.Name, cam.Live.FPS))
			case d.MinScore <= 0 || d.MinScore >= 1:
				errs = append(errs, fmt.Errorf("camera %q: detect.min_score must be between 0 and 1", cam.Name))
			case d.OffDelay < 1:
				errs = append(errs, fmt.Errorf("camera %q: detect.off_delay must be at least 1 second", cam.Name))
			case len(d.Objects) == 0:
				errs = append(errs, fmt.Errorf("camera %q: detect.objects is empty; set detect.enabled: false instead", cam.Name))
			}
			for _, label := range d.Objects {
				if !knownLabels[label] {
					errs = append(errs, fmt.Errorf("camera %q: detect.objects: unknown label %q (labels look like person, car, dog, cell_phone)", cam.Name, label))
				}
			}
			for _, label := range sortedKeys(d.Filters) {
				f, at := d.Filters[label], fmt.Sprintf("camera %q: detect.filters.%s", cam.Name, label)
				switch {
				case !slices.Contains(d.Objects, label):
					errs = append(errs, fmt.Errorf("%s: %s isn't in detect.objects, so the filter would never apply", at, label))
				case f.MinScore < 0 || f.MinScore >= 1:
					errs = append(errs, fmt.Errorf("%s.min_score must be between 0 and 1", at))
				case f.MinArea < 0 || f.MinArea >= 1 || f.MaxArea < 0 || f.MaxArea > 1:
					errs = append(errs, fmt.Errorf("%s: min_area and max_area are shares of the frame, between 0 and 1 (0.01 is 1%%)", at))
				case f.MaxArea > 0 && f.MinArea >= f.MaxArea:
					errs = append(errs, fmt.Errorf("%s: min_area must be smaller than max_area", at))
				}
			}
		}
		for _, name := range sortedKeys(cam.Zones) {
			z, at := cam.Zones[name], fmt.Sprintf("camera %q: zones.%s", cam.Name, name)
			switch {
			case !cameraName.MatchString(name):
				errs = append(errs, fmt.Errorf("%s: zone names must be lowercase letters, digits, - or _", at))
			case z == nil || len(z.Coordinates) == 0:
				errs = append(errs, fmt.Errorf("%s needs coordinates", at))
			case !cam.Detect.IsEnabled() || !cam.Motion.IsEnabled():
				errs = append(errs, fmt.Errorf("%s: zones need object detection, which is off for this camera", at))
			case z.Inertia < 1:
				errs = append(errs, fmt.Errorf("%s.inertia must be at least 1 frame", at))
			case z.LoiteringTime < 0:
				errs = append(errs, fmt.Errorf("%s.loitering_time must be 0 or more seconds", at))
			}
			if z == nil {
				continue
			}
			for _, label := range z.Objects {
				if !slices.Contains(cam.Detect.Objects, label) {
					errs = append(errs, fmt.Errorf("%s.objects: %s isn't in detect.objects, so it's never detected", at, label))
				}
			}
		}
		for i, l := range []ReviewLevel{cam.Review.Alerts, cam.Review.Detections} {
			at := fmt.Sprintf("camera %q: review.%s", cam.Name, []string{"alerts", "detections"}[i])
			if l.CutoffTime < 1 {
				errs = append(errs, fmt.Errorf("%s.cutoff_time must be at least 1 second", at))
			}
			for _, label := range l.Labels {
				if !knownLabels[label] {
					errs = append(errs, fmt.Errorf("%s.labels: unknown label %q (labels look like person, car, dog, cell_phone)", at, label))
				}
			}
			for _, zone := range l.RequiredZones {
				if _, ok := cam.Zones[zone]; !ok {
					errs = append(errs, fmt.Errorf("%s.required_zones: there's no zone %q in zones", at, zone))
				}
			}
		}
		for _, name := range sortedKeys(m.Mask) {
			if mk := m.Mask[name]; mk == nil || len(mk.Coordinates) == 0 {
				errs = append(errs, fmt.Errorf("camera %q: motion.mask.%s needs coordinates", cam.Name, name))
			}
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

func (c *Config) retainDays(cam *Camera) int {
	if cam.Record.RetainDays != nil {
		return *cam.Record.RetainDays
	}
	return c.Storage.RetainDays
}

func (c *Config) continuousDays(cam *Camera) float64 {
	if cam.Record.ContinuousDays != nil {
		return *cam.Record.ContinuousDays
	}
	return c.Storage.ContinuousDays
}

// CameraContinuousDays returns, for each camera with motion detection on
// and a continuous_days above 0, after how many days its recordings without
// motion are deleted. Cameras without motion detection aren't listed: all
// their recordings would look motionless.
func (c *Config) CameraContinuousDays() map[string]float64 {
	out := map[string]float64{}
	for name, cam := range c.Cameras {
		if d := c.continuousDays(cam); d > 0 && cam.Motion.IsEnabled() {
			out[name] = d
		}
	}
	return out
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

// knownLabels are the labels the detection model can report.
var knownLabels = func() map[string]bool {
	m := map[string]bool{}
	for _, l := range detect.Labels() {
		m[l] = true
	}
	return m
}()
