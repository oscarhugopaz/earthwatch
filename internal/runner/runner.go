// Package runner executes a watch through the earth CLI and writes a snapshot.
package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oscarhugopaz/earthwatch/internal/spec"
)

// Options controls one runner invocation.
type Options struct {
	EarthBin string
	OutDir   string
	DryRun   bool
	Stdout   io.Writer
	Stderr   io.Writer
}

// Snapshot is the JSON contract consumed by the viewer.
type Snapshot struct {
	Watch   WatchSnapshot    `json:"watch"`
	Metrics []MetricSnapshot `json:"metrics"`
	Source  string           `json:"source"`
}

// WatchSnapshot is the watch metadata rendered by the viewer.
type WatchSnapshot struct {
	Name        string    `json:"name"`
	Title       string    `json:"title,omitempty"`
	Status      string    `json:"status"`
	Area        string    `json:"area"`
	BBox        []float64 `json:"bbox"`
	Window      string    `json:"window"`
	Every       string    `json:"every"`
	TTL         string    `json:"ttl"`
	Visibility  string    `json:"visibility"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// MetricSnapshot is one observation rendered by the viewer.
type MetricSnapshot struct {
	Observation    string  `json:"observation"`
	Index          string  `json:"index"`
	Interval       string  `json:"interval,omitempty"`
	Scenes         int     `json:"scenes"`
	MeanCloudCover float64 `json:"mean_cloud_cover"`
	BestScene      string  `json:"best_scene,omitempty"`
	Series         []Point `json:"series"`
}

// Point is one aggregation interval.
type Point struct {
	From string   `json:"from"`
	To   string   `json:"to"`
	Mean *float64 `json:"mean"`
}

type earthResult struct {
	Observation    string   `json:"observation"`
	Scenes         int      `json:"scenes"`
	MeanCloudCover *float64 `json:"mean_cloud_cover"`
	BestScene      *struct {
		DateTime string `json:"datetime"`
	} `json:"best_scene"`
	Index *struct {
		Title     string `json:"title"`
		Interval  string `json:"interval"`
		Intervals []struct {
			From string   `json:"from"`
			To   string   `json:"to"`
			Mean *float64 `json:"mean"`
		} `json:"intervals"`
	} `json:"index"`
}

// Run executes every metric in the watch and writes <OutDir>/<name>.json.
func Run(ctx context.Context, watch *spec.Watch, opts Options) (*Snapshot, string, error) {
	earthBin := strings.TrimSpace(opts.EarthBin)
	if earthBin == "" {
		earthBin = "earth"
	}
	if _, err := exec.LookPath(earthBin); err != nil {
		return nil, "", fmt.Errorf("earth binary %q not found in PATH: install earth-cli or set EARTH_BIN", earthBin)
	}
	if opts.Stdout == nil {
		opts.Stdout = io.Discard
	}
	if opts.Stderr == nil {
		opts.Stderr = io.Discard
	}
	if opts.OutDir == "" {
		opts.OutDir = "data"
	}

	now := time.Now().UTC()
	expiresAt, err := addDuration(now, watch.Spec.TTL)
	if err != nil {
		return nil, "", fmt.Errorf("invalid ttl %q: %w", watch.Spec.TTL, err)
	}

	snapshot := &Snapshot{
		Watch: WatchSnapshot{
			Name:       watch.Metadata.Name,
			Title:      firstNonEmpty(watch.Metadata.Title, watch.Metadata.Name),
			Status:     "active",
			Area:       firstNonEmpty(watch.Metadata.Title, watch.Metadata.Name),
			BBox:       watch.Spec.Area.BBox,
			Window:     watch.Spec.Window,
			Every:      watch.Spec.Every,
			TTL:        watch.Spec.TTL,
			Visibility: watch.Spec.Visibility,
			CreatedAt:  now,
			ExpiresAt:  expiresAt,
		},
		Source: "live Copernicus CDSE run via earth-cli",
	}

	for _, metric := range watch.Spec.Metrics {
		fmt.Fprintf(opts.Stderr, "  %s ...\n", metric.Observation)
		args := []string{
			"observe", metric.Observation,
			"--bbox", watch.BBoxString(),
			"--since", watch.Spec.Window,
			"--json",
		}
		if metric.Resolution > 0 {
			args = append(args, "--resolution", strconv.FormatFloat(metric.Resolution, 'g', -1, 64))
		}
		if metric.Index != "" {
			args = append(args, "--index", metric.Index)
		}
		if metric.Interval != "" {
			args = append(args, "--interval", metric.Interval)
		}
		if opts.DryRun {
			args = append(args, "--dry-run")
		}

		cmd := exec.CommandContext(ctx, earthBin, args...)
		cmd.Stderr = opts.Stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, "", fmt.Errorf("%s: earth observe failed: %w", metric.Observation, err)
		}
		if !json.Valid(out) {
			return nil, "", fmt.Errorf("%s: earth observe returned invalid JSON", metric.Observation)
		}
		var result earthResult
		if err := json.Unmarshal(out, &result); err != nil {
			return nil, "", fmt.Errorf("%s: decode earth output: %w", metric.Observation, err)
		}
		snapshot.Metrics = append(snapshot.Metrics, toMetric(metric, result))
	}

	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return nil, "", fmt.Errorf("create output directory: %w", err)
	}
	path := filepath.Join(opts.OutDir, watch.Metadata.Name+".json")
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return nil, "", fmt.Errorf("encode snapshot: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return nil, "", fmt.Errorf("write snapshot: %w", err)
	}
	return snapshot, path, nil
}

func toMetric(metric spec.Metric, result earthResult) MetricSnapshot {
	out := MetricSnapshot{
		Observation: firstNonEmpty(result.Observation, metric.Observation),
		Scenes:      result.Scenes,
		Series:      []Point{},
	}
	if result.MeanCloudCover != nil {
		out.MeanCloudCover = *result.MeanCloudCover
	}
	if result.BestScene != nil {
		out.BestScene = dateOnly(result.BestScene.DateTime)
	}
	if result.Index == nil {
		return out
	}
	out.Index = result.Index.Title
	out.Interval = result.Index.Interval
	for _, interval := range result.Index.Intervals {
		out.Series = append(out.Series, Point{
			From: dateOnly(interval.From),
			To:   dateOnly(interval.To),
			Mean: interval.Mean,
		})
	}
	return out
}

// PrintSummary writes a compact human-readable result.
func PrintSummary(w io.Writer, snapshot *Snapshot, path string) {
	fmt.Fprintf(w, "watch %s\n", snapshot.Watch.Name)
	fmt.Fprintf(w, "  title     %s\n", snapshot.Watch.Title)
	fmt.Fprintf(w, "  area      %s\n", formatBBox(snapshot.Watch.BBox))
	fmt.Fprintf(w, "  metrics   %s\n", metricNames(snapshot.Metrics))
	fmt.Fprintf(w, "  window    %s · every %s · ttl %s\n", snapshot.Watch.Window, snapshot.Watch.Every, snapshot.Watch.TTL)
	fmt.Fprintf(w, "  expires   %s\n", snapshot.Watch.ExpiresAt.Format("2006-01-02 15:04 UTC"))
	fmt.Fprintf(w, "  output    %s\n", path)
	for _, metric := range snapshot.Metrics {
		if metric.Index == "" {
			fmt.Fprintf(w, "  %-10s  no index computed (check Copernicus credentials)\n", metric.Observation)
			continue
		}
		latest := latestMean(metric.Series)
		fmt.Fprintf(w, "  %-10s  %s %s · %d scenes · %.1f%% cloud\n",
			metric.Observation, metric.Index, formatMean(latest), metric.Scenes, metric.MeanCloudCover)
	}
}

func latestMean(series []Point) *float64 {
	for i := len(series) - 1; i >= 0; i-- {
		if series[i].Mean != nil {
			return series[i].Mean
		}
	}
	return nil
}

func formatMean(value *float64) string {
	if value == nil {
		return "—"
	}
	return strconv.FormatFloat(*value, 'f', 3, 64)
}

func metricNames(metrics []MetricSnapshot) string {
	names := make([]string, 0, len(metrics))
	for _, metric := range metrics {
		names = append(names, metric.Observation)
	}
	return strings.Join(names, ", ")
}

func formatBBox(bbox []float64) string {
	parts := make([]string, 0, len(bbox))
	for _, value := range bbox {
		parts = append(parts, strconv.FormatFloat(value, 'g', -1, 64))
	}
	return strings.Join(parts, ",")
}

func dateOnly(value string) string {
	if len(value) >= 10 {
		return value[:10]
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func addDuration(from time.Time, raw string) (time.Time, error) {
	if len(raw) < 2 {
		return time.Time{}, fmt.Errorf("duration is too short")
	}
	unit := raw[len(raw)-1]
	number := raw[:len(raw)-1]
	n, err := strconv.Atoi(number)
	if err != nil || n <= 0 {
		return time.Time{}, fmt.Errorf("invalid duration %q", raw)
	}
	switch unit {
	case 'h':
		return from.Add(time.Duration(n) * time.Hour), nil
	case 'd':
		return from.Add(time.Duration(n) * 24 * time.Hour), nil
	case 'w':
		return from.Add(time.Duration(n) * 7 * 24 * time.Hour), nil
	default:
		return time.Time{}, fmt.Errorf("unsupported duration unit %q", string(unit))
	}
}
