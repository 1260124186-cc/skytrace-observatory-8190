package execution

import (
	"example.com/skytrace-observatory/internal/domain"
	"fmt"
	"sort"
	"time"
)

type TimelineItem struct {
	At       time.Time `json:"at"`
	Label    string    `json:"label"`
	Terminal bool      `json:"terminal"`
}

func BuildTimeline(events []domain.ExecutionEvent) []TimelineItem {
	out := make([]TimelineItem, 0, len(events))
	for _, event := range events {
		label := string(event.Kind)
		if event.Kind == domain.EventSampled {
			label = "sample " + itoa(event.ExposureSeconds) + "s"
		}
		out = append(out, TimelineItem{At: event.At, Label: label, Terminal: event.IsTerminal()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}
func TimelineDuration(items []TimelineItem) time.Duration {
	if len(items) < 2 {
		return 0
	}
	return items[len(items)-1].At.Sub(items[0].At)
}
func IsChronological(items []TimelineItem) bool {
	for index := 1; index < len(items); index++ {
		if items[index].At.Before(items[index-1].At) {
			return false
		}
	}
	return true
}
func FinalLabel(items []TimelineItem) string {
	if len(items) == 0 {
		return ""
	}
	return items[len(items)-1].Label
}
func HasTerminal(items []TimelineItem) bool {
	for _, item := range items {
		if item.Terminal {
			return true
		}
	}
	return false
}
func EventCountByKind(events []domain.ExecutionEvent) map[domain.EventKind]int {
	out := map[domain.EventKind]int{}
	for _, event := range events {
		out[event.Kind]++
	}
	return out
}
func itoa(value int) string { return fmt.Sprintf("%d", value) }
