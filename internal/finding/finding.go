package finding

import (
	"encoding/json"
	"time"

	"github.com/maiktv90/carewoche/internal/i18n"
)

type Area string

const (
	Security  Area = "security"
	Backup    Area = "backup"
	Processes Area = "processes"
	Storage   Area = "storage"
	Cleanup   Area = "cleanup"
)

var AreaOrder = []Area{Security, Backup, Processes, Storage, Cleanup}

var areaLabels = map[Area]i18n.Text{
	Security:  {En: "Security", De: "Sicherheit"},
	Backup:    {En: "Backup", De: "Backup"},
	Processes: {En: "Processes", De: "Prozesse"},
	Storage:   {En: "Storage", De: "Speicher"},
	Cleanup:   {En: "Cleanup", De: "Aufräumen"},
}

func (a Area) Label(lang i18n.Lang) string {
	if label, known := areaLabels[a]; known {
		return lang.T(label)
	}
	return string(a)
}

type Severity int

const (
	Info Severity = iota
	Warning
	Critical
)

func (s Severity) String() string {
	switch s {
	case Critical:
		return "critical"
	case Warning:
		return "warning"
	}
	return "info"
}

func (s Severity) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

type ActionKind string

const (
	Trash  ActionKind = "trash"
	Quit   ActionKind = "quit"
	Reveal ActionKind = "reveal"
	Run    ActionKind = "run"
	Copy   ActionKind = "copy"
)

type Action struct {
	Kind       ActionKind `json:"kind"`
	Label      string     `json:"label"`
	Target     string     `json:"target,omitempty"`
	Command    string     `json:"command,omitempty"`
	NeedsAdmin bool       `json:"needsAdmin,omitempty"`
}

type Finding struct {
	ID        string     `json:"id"`
	Area      Area       `json:"area"`
	Severity  Severity   `json:"severity"`
	Title     string     `json:"title"`
	Detail    string     `json:"detail,omitempty"`
	Path      string     `json:"path,omitempty"`
	SizeBytes int64      `json:"sizeBytes,omitempty"`
	Since     *time.Time `json:"since,omitempty"`
	Actions   []Action   `json:"actions,omitempty"`
}

var (
	revealLabel = i18n.Text{En: "Show in Finder", De: "Im Finder zeigen"}
	trashLabel  = i18n.Text{En: "Move to Trash", De: "In den Papierkorb"}
)

func RevealAction(path string, lang i18n.Lang) Action {
	return Action{Kind: Reveal, Label: lang.T(revealLabel), Target: path}
}

func TrashAction(path string, lang i18n.Lang) Action {
	return Action{Kind: Trash, Label: lang.T(trashLabel), Target: path}
}
