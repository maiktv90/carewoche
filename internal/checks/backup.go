package checks

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/maiktv90/carewoche/internal/finding"
	"github.com/maiktv90/carewoche/internal/human"
	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

const staleBackupAge = 7 * 24 * time.Hour

var (
	msgNoBackup          = i18n.Text{En: "No backup configured", De: "Kein Backup eingerichtet"}
	msgNoBackupDetail    = i18n.Text{En: "If the SSD fails or the Mac is stolen, every unpushed project, key and document is gone. Set up Time Machine on an encrypted external SSD, plus an off-site copy.", De: "Fällt die SSD aus oder wird der Mac gestohlen, sind alle nicht gepushten Projekte, Schlüssel und Dokumente weg. Time Machine auf eine verschlüsselte externe SSD einrichten, dazu eine Kopie außer Haus."}
	msgBackupUnknown     = i18n.Text{En: "Time of the last backup is unreadable", De: "Zeitpunkt des letzten Backups nicht lesbar"}
	msgBackupUnknownHint = i18n.Text{En: "tmutil needs Full Disk Access for this.", De: "tmutil braucht dafür Festplattenvollzugriff."}
	msgBackupStale       = i18n.Text{En: "Last backup %s ago", De: "Letztes Backup vor %s"}
	msgBackupStaleDetail = i18n.Text{En: "Connect the backup drive or check why Time Machine is not running.", De: "Backup-Medium anschließen oder prüfen, warum Time Machine nicht läuft."}
)

var backupStamp = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}-\d{6})`)

func Backup(ctx context.Context, env system.Env) ([]finding.Finding, error) {
	destinations, err := env.Runner.Run(ctx, "tmutil", "destinationinfo")
	if err != nil && !strings.Contains(string(destinations), "No destinations configured") {
		return nil, fmt.Errorf("tmutil destinationinfo: %w", err)
	}
	if strings.Contains(string(destinations), "No destinations configured") {
		return []finding.Finding{{
			ID:       "backup/none",
			Area:     finding.Backup,
			Severity: finding.Critical,
			Title:    env.Lang.T(msgNoBackup),
			Detail:   env.Lang.T(msgNoBackupDetail),
		}}, nil
	}

	latest, err := env.Runner.Run(ctx, "tmutil", "latestbackup")
	stamp := backupStamp.FindString(string(latest))
	if err != nil || stamp == "" {
		return []finding.Finding{{
			ID:       "backup/unknown",
			Area:     finding.Backup,
			Severity: finding.Info,
			Title:    env.Lang.T(msgBackupUnknown),
			Detail:   env.Lang.T(msgBackupUnknownHint),
		}}, nil
	}
	taken, err := time.ParseInLocation("2006-01-02-150405", stamp, time.Local)
	if err != nil {
		return nil, fmt.Errorf("tmutil latestbackup: unexpected timestamp format")
	}
	age := env.Now().Sub(taken)
	if age < staleBackupAge {
		return nil, nil
	}
	return []finding.Finding{{
		ID:       "backup/stale",
		Area:     finding.Backup,
		Severity: finding.Warning,
		Title:    env.Lang.T(msgBackupStale, human.Duration(age, env.Lang)),
		Detail:   env.Lang.T(msgBackupStaleDetail),
		Since:    &taken,
	}}, nil
}
