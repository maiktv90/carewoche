package human

import (
	"fmt"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/i18n"
)

func Bytes(n int64, lang i18n.Lang) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	value := float64(n)
	unit := 0
	for value >= 1000 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	if unit == 0 {
		return fmt.Sprintf("%d B", n)
	}
	formatted := fmt.Sprintf("%.1f %s", value, units[unit])
	if lang == i18n.German {
		formatted = strings.Replace(formatted, ".", ",", 1)
	}
	return formatted
}

var (
	daysHours    = i18n.Text{En: "%dd %dh", De: "%d Tg. %d Std."}
	hoursMinutes = i18n.Text{En: "%dh %dm", De: "%d Std. %d Min."}
	minutesOnly  = i18n.Text{En: "%dm", De: "%d Min."}
	underMinute  = i18n.Text{En: "under 1m", De: "unter 1 Min."}
)

func Duration(d time.Duration, lang i18n.Lang) string {
	days := int(d / (24 * time.Hour))
	hours := int(d/time.Hour) % 24
	minutes := int(d/time.Minute) % 60
	switch {
	case days > 0:
		return lang.T(daysHours, days, hours)
	case hours > 0:
		return lang.T(hoursMinutes, hours, minutes)
	case minutes > 0:
		return lang.T(minutesOnly, minutes)
	}
	return lang.T(underMinute)
}
