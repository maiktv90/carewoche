package history

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/checks"
)

const (
	dayLayout     = "2006-01-02"
	filePrefix    = "samples-"
	fileSuffix    = ".jsonl"
	minCPUPercent = 1.0
	minRSSBytes   = 200_000_000
)

type Usage struct {
	Owner    string  `json:"owner"`
	CPU      float64 `json:"cpuPercent"`
	RSSBytes int64   `json:"rssBytes"`
}

type Sample struct {
	Time  time.Time `json:"t"`
	Usage []Usage   `json:"u"`
}

func SampleOf(procs []checks.Process, at time.Time) Sample {
	byOwner := map[string]*Usage{}
	for _, p := range procs {
		usage, seen := byOwner[p.Owner()]
		if !seen {
			usage = &Usage{Owner: p.Owner()}
			byOwner[p.Owner()] = usage
		}
		usage.CPU += p.CPU
		usage.RSSBytes += p.RSSBytes
	}
	sample := Sample{Time: at.UTC()}
	for _, usage := range byOwner {
		if usage.CPU >= minCPUPercent || usage.RSSBytes >= minRSSBytes {
			sample.Usage = append(sample.Usage, *usage)
		}
	}
	slices.SortFunc(sample.Usage, func(a, b Usage) int { return cmp.Compare(a.Owner, b.Owner) })
	return sample
}

type Store struct {
	Dir       string
	Retention time.Duration
}

func (s Store) Append(sample Sample) error {
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(s.Dir, filePrefix+sample.Time.Format(dayLayout)+fileSuffix)
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	line, err := json.Marshal(sample)
	if err != nil {
		file.Close()
		return err
	}
	_, writeErr := file.Write(append(line, '\n'))
	return errors.Join(writeErr, file.Close(), s.prune(sample.Time))
}

func (s Store) prune(now time.Time) error {
	cutoff := now.Add(-s.Retention).Format(dayLayout)
	days, err := s.days()
	if err != nil {
		return err
	}
	var errs []error
	for _, day := range days {
		if day < cutoff {
			errs = append(errs, os.Remove(s.pathFor(day)))
		}
	}
	return errors.Join(errs...)
}

func (s Store) days() ([]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var days []string
	for _, entry := range entries {
		day, found := strings.CutPrefix(entry.Name(), filePrefix)
		if !found {
			continue
		}
		if day, found = strings.CutSuffix(day, fileSuffix); found {
			days = append(days, day)
		}
	}
	slices.Sort(days)
	return days, nil
}

func (s Store) pathFor(day string) string {
	return filepath.Join(s.Dir, filePrefix+day+fileSuffix)
}

func (s Store) Since(from time.Time) ([]Sample, error) {
	days, err := s.days()
	if err != nil {
		return nil, err
	}
	firstDay := from.UTC().Format(dayLayout)
	var samples []Sample
	for _, day := range days {
		if day < firstDay {
			continue
		}
		read, err := readSamples(s.pathFor(day), from)
		if err != nil {
			return nil, err
		}
		samples = append(samples, read...)
	}
	return samples, nil
}

func readSamples(path string, from time.Time) ([]Sample, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var samples []Sample
	for scanner.Scan() {
		var sample Sample
		if json.Unmarshal(scanner.Bytes(), &sample) != nil {
			continue
		}
		if !sample.Time.Before(from) {
			samples = append(samples, sample)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return samples, nil
}

type Summary struct {
	Owner       string    `json:"owner"`
	AverageCPU  float64   `json:"averageCpuPercent"`
	PeakCPU     float64   `json:"peakCpuPercent"`
	PeakRSS     int64     `json:"peakRssBytes"`
	ActiveShare float64   `json:"activeShare"`
	FirstSeen   time.Time `json:"firstSeen"`
	LastSeen    time.Time `json:"lastSeen"`
}

func Summarize(samples []Sample) []Summary {
	if len(samples) == 0 {
		return nil
	}
	byOwner := map[string]*Summary{}
	totalCPU := map[string]float64{}
	activeSamples := map[string]int{}
	for _, sample := range samples {
		for _, usage := range sample.Usage {
			summary, seen := byOwner[usage.Owner]
			if !seen {
				summary = &Summary{Owner: usage.Owner, FirstSeen: sample.Time}
				byOwner[usage.Owner] = summary
			}
			summary.LastSeen = sample.Time
			summary.PeakCPU = max(summary.PeakCPU, usage.CPU)
			summary.PeakRSS = max(summary.PeakRSS, usage.RSSBytes)
			totalCPU[usage.Owner] += usage.CPU
			activeSamples[usage.Owner]++
		}
	}
	summaries := make([]Summary, 0, len(byOwner))
	for owner, summary := range byOwner {
		summary.AverageCPU = totalCPU[owner] / float64(len(samples))
		summary.ActiveShare = float64(activeSamples[owner]) / float64(len(samples))
		summaries = append(summaries, *summary)
	}
	slices.SortFunc(summaries, func(a, b Summary) int {
		return cmp.Or(cmp.Compare(b.AverageCPU, a.AverageCPU), cmp.Compare(b.PeakRSS, a.PeakRSS), cmp.Compare(a.Owner, b.Owner))
	})
	return summaries
}
