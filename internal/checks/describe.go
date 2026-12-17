package checks

import (
	"context"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system"
)

type jvmRole struct {
	mainClass string
	label     i18n.Text
}

var jvmRoles = []jvmRole{
	{"org.gradle.launcher.daemon.bootstrap.GradleDaemon", i18n.Text{En: "Gradle daemon", De: "Gradle-Daemon"}},
	{"worker.org.gradle.process.internal.worker.GradleWorkerMain", i18n.Text{En: "Gradle worker", De: "Gradle-Worker"}},
	{"org.gradle.wrapper.GradleWrapperMain", i18n.Text{En: "Gradle build", De: "Gradle-Build"}},
	{"gradle-wrapper.jar", i18n.Text{En: "Gradle build", De: "Gradle-Build"}},
	{"org.jetbrains.kotlin.daemon.KotlinCompileDaemon", i18n.Text{En: "Kotlin compile daemon", De: "Kotlin-Compile-Daemon"}},
	{"org.jetbrains.idea.maven.server.RemoteMavenServer", i18n.Text{En: "Maven import (IntelliJ)", De: "Maven-Import (IntelliJ)"}},
	{"org.codehaus.plexus.classworlds.launcher.Launcher", i18n.Text{En: "Maven build", De: "Maven-Build"}},
	{"org.jetbrains.jps.cmdline.Launcher", i18n.Text{En: "IntelliJ build", De: "IntelliJ-Build"}},
}

var gradleDaemonVersion = i18n.Text{En: "Gradle daemon %s", De: "Gradle-Daemon %s"}

// Reads the JVM main class (jps -l) and the working directory (lsof), never the arguments, which can contain tokens.
func Describe(ctx context.Context, env system.Env, procs []Process, pids []int) {
	byPID := make(map[int]*Process, len(procs))
	for i := range procs {
		byPID[procs[i].PID] = &procs[i]
	}
	wanted := map[int]bool{}
	for _, pid := range pids {
		if p, found := byPID[pid]; found {
			wanted[pid] = true
			if p.ParentPID > 1 {
				wanted[p.ParentPID] = true
			}
		}
	}
	if len(wanted) == 0 {
		return
	}

	workingDirs := listWorkingDirs(ctx, env, wanted)
	mainClasses := listMainClasses(ctx, env, procs, wanted)
	for pid := range wanted {
		p := byPID[pid]
		if p == nil || p.User != env.User {
			continue
		}
		if dir := workingDirs[pid]; strings.HasPrefix(dir, env.Home+string(filepath.Separator)) {
			p.WorkingDir = dir
		}
		p.Role = roleOf(mainClasses[pid], p.WorkingDir, env)
	}
	for _, pid := range pids {
		p := byPID[pid]
		if p == nil {
			continue
		}
		if parent := byPID[p.ParentPID]; parent != nil && p.ParentPID > 1 {
			p.Parent = parent.Label()
		}
	}
}

func listWorkingDirs(ctx context.Context, env system.Env, wanted map[int]bool) map[int]string {
	var pids []string
	for pid := range wanted {
		pids = append(pids, strconv.Itoa(pid))
	}
	slices.Sort(pids)
	out, _ := env.Runner.Run(ctx, "lsof", "-a", "-d", "cwd", "-p", strings.Join(pids, ","), "-Fpn")
	dirs := map[int]string{}
	pid := 0
	for line := range strings.Lines(string(out)) {
		line = strings.TrimRight(line, "\n")
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n") && pid != 0:
			dirs[pid] = line[1:]
		}
	}
	return dirs
}

func listMainClasses(ctx context.Context, env system.Env, procs []Process, wanted map[int]bool) map[int]string {
	classes := map[int]string{}
	queried := map[string]bool{}
	for _, p := range procs {
		if !wanted[p.PID] || p.Command != "java" || !filepath.IsAbs(p.executable) {
			continue
		}
		jps := filepath.Join(filepath.Dir(p.executable), "jps")
		if queried[jps] {
			continue
		}
		queried[jps] = true
		out, err := env.Runner.Run(ctx, jps, "-l")
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(out)) {
			pid, main, found := strings.Cut(strings.TrimSpace(line), " ")
			if n, err := strconv.Atoi(pid); found && err == nil {
				classes[n] = main
			}
		}
	}
	return classes
}

func roleOf(mainClass, workingDir string, env system.Env) string {
	if mainClass == "" || strings.HasPrefix(mainClass, "--") {
		return ""
	}
	for _, role := range jvmRoles {
		if mainClass == role.mainClass || filepath.Base(mainClass) == role.mainClass {
			if role.mainClass == jvmRoles[0].mainClass && filepath.Base(filepath.Dir(workingDir)) == "daemon" {
				return env.Lang.T(gradleDaemonVersion, filepath.Base(workingDir))
			}
			return env.Lang.T(role.label)
		}
	}
	if strings.HasSuffix(mainClass, ".jar") {
		return strings.TrimSuffix(filepath.Base(mainClass), ".jar")
	}
	return mainClass[strings.LastIndex(mainClass, ".")+1:]
}
