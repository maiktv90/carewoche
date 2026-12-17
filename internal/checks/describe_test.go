package checks

import (
	"context"
	"strings"
	"testing"

	"github.com/maiktv90/carewoche/internal/i18n"
	"github.com/maiktv90/carewoche/internal/system/systemtest"
)

const javaHome = "/jdk/Contents/Home/bin"

func gradleProcesses() []byte {
	return []byte(`  100 1 tester  1.0  900000 03:00:00 ` + javaHome + `/java
  200 100 tester  95.0  7000000 00:20:00 ` + javaHome + `/java
  300 1 tester  0.5  500000 01:00:00 /usr/local/bin/node
`)
}

func TestDescribeNamesJvmRoleProjectAndParent(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Runner = systemtest.Runner{
		"lsof -a -d cwd -p 100,200 -Fpn": {Out: "p100\nfcwd\nn" + env.Home + "/.gradle/daemon/9.4.0\np200\nfcwd\nn" + env.Home + "/work/one-office\n"},
		javaHome + "/jps -l":             {Out: "100 org.gradle.launcher.daemon.bootstrap.GradleDaemon\n200 worker.org.gradle.process.internal.worker.GradleWorkerMain\n"},
	}
	procs := parsePS(gradleProcesses(), systemtest.Now)

	Describe(context.Background(), env, procs, []int{200})

	worker := procs[1]
	if worker.Role != "Gradle worker" || worker.WorkingDir != env.Home+"/work/one-office" || worker.Parent != "Gradle daemon 9.4.0 (java)" {
		t.Errorf("worker %+v", worker)
	}
	if worker.Label() != "Gradle worker (java)" {
		t.Errorf("label %q", worker.Label())
	}
	finding := ProcessFindings(procs, env)[0]
	if !strings.Contains(finding.Title, "Gradle worker (java)") || !strings.Contains(finding.Detail, "Working directory ~/work/one-office. Started by Gradle daemon 9.4.0") {
		t.Errorf("finding %+v", finding)
	}
}

func TestDescribeNeedsNoJdkOrLsof(t *testing.T) {
	env := systemtest.Env(t, nil)
	procs := parsePS(gradleProcesses(), systemtest.Now)

	Describe(context.Background(), env, procs, []int{200, 300})

	if procs[1].Role != "" || procs[1].WorkingDir != "" || procs[1].Parent != "java" {
		t.Errorf("without jps and lsof only the parent name is known: %+v", procs[1])
	}
}

func TestRoleOf(t *testing.T) {
	env := systemtest.Env(t, nil)
	env.Lang = i18n.German
	for mainClass, want := range map[string]string{
		"org.jetbrains.kotlin.daemon.KotlinCompileDaemon":         "Kotlin-Compile-Daemon",
		"/home/tester/work/app/gradle/wrapper/gradle-wrapper.jar": "Gradle-Build",
		"/opt/services/billing-service.jar":                       "billing-service",
		"com.example.billing.Application":                         "Application",
		"-- process information unavailable":                      "",
		"org.gradle.launcher.daemon.bootstrap.GradleDaemon":       "Gradle-Daemon",
	} {
		if got := roleOf(mainClass, "", env); got != want {
			t.Errorf("roleOf(%q) = %q, want %q", mainClass, got, want)
		}
	}
}
