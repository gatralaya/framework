package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/insights"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
)

type tasksStarterUser struct {
	ID string `json:"id"`
}

func TestSignupAPISeedsTasksVisibleThroughTasksAPI(t *testing.T) {
	sent := stubOTPSender(t, false)
	t.Setenv("GATRA_DEV", "")
	t.Setenv("APP_ENV", "production")
	cfg := framework.Default()
	cfg.DatabaseURL = filepath.Join(t.TempDir(), "onboarding.db")
	cfg.SessionSecret = "onboarding-test-secret"
	app, err := framework.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	t.Cleanup(func() { _ = app.TenantDatabases().Close(t.Context()) })

	previousCurrentUser := framework.CurrentUser
	previousResolveCurrentUser := framework.ResolveCurrentUser
	t.Cleanup(func() {
		framework.CurrentUser = previousCurrentUser
		framework.ResolveCurrentUser = previousResolveCurrentUser
	})
	Register(app)
	tasks.Register(app)
	insights.Register(app)

	server := httptest.NewServer(app.Mux())
	defer server.Close()

	requestResponse, err := http.Post(
		server.URL+"/api/auth/otp/request",
		"application/json",
		strings.NewReader(`{"email":"e2e@example.com"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = requestResponse.Body.Close() }()
	if requestResponse.StatusCode != http.StatusOK {
		t.Fatalf("OTP request status = %d", requestResponse.StatusCode)
	}
	var otpResponse struct {
		DevCode string `json:"dev_code"`
	}
	if err := json.NewDecoder(requestResponse.Body).Decode(&otpResponse); err != nil {
		t.Fatal(err)
	}
	if otpResponse.DevCode != "" || len(sent["e2e@example.com"]) != 6 {
		t.Fatalf("OTP development code = %q; sent code = %q", otpResponse.DevCode, sent["e2e@example.com"])
	}

	verifyResponse, err := http.Post(
		server.URL+"/api/auth/otp/verify",
		"application/json",
		strings.NewReader(`{"email":"e2e@example.com","code":"`+sent["e2e@example.com"]+`"}`),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = verifyResponse.Body.Close() }()
	if verifyResponse.StatusCode != http.StatusOK {
		t.Fatalf("OTP verify status = %d", verifyResponse.StatusCode)
	}
	var verify struct {
		User tasksStarterUser `json:"user"`
	}
	if err := json.NewDecoder(verifyResponse.Body).Decode(&verify); err != nil {
		t.Fatal(err)
	}
	if verify.User.ID == "" {
		t.Fatal("verify response tidak memiliki user ID")
	}
	tenantDB, err := app.TenantDatabases().Open(verify.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer tenantDB.Release()
	tenantTasks, err := tasks.NewRepository(tenantDB.DB).ListTasks(verify.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tenantTasks) != 20 {
		t.Fatalf("starter active tasks di database tenant = %d; want 20", len(tenantTasks))
	}
	personalWorkspace, err := tasks.NewService(tasks.NewRepository(tenantDB.DB)).PersonalWorkspace(verify.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	starterSprints, err := sprints.NewRepository(tenantDB.DB).List(context.Background(), personalWorkspace.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(starterSprints) != 5 || starterSprints[0].Name != "Sprint 1" {
		t.Fatalf("starter sprints = %+v; want five sprints starting with Sprint 1", starterSprints)
	}
	assigned, backlog := 0, 0
	for _, task := range tenantTasks {
		if task.SprintID == nil {
			backlog++
		} else if *task.SprintID == starterSprints[0].ID {
			assigned++
		}
	}
	if assigned < 4 || backlog != 2 {
		t.Fatalf("starter active distribution = %d sprint, %d backlog; want at least 4 sprint and 2 backlog", assigned, backlog)
	}
	processed, err := tasks.ProcessStatusOutboxBatch(context.Background(), tenantDB.DB, 50)
	if err != nil {
		t.Fatalf("process starter status history: %v", err)
	}
	if processed != 14 {
		t.Fatalf("processed starter status events = %d, want 14", processed)
	}
	var sessionCookie *http.Cookie
	for _, cookie := range verifyResponse.Cookies() {
		if cookie.Name == "gatra_session" {
			sessionCookie = cookie
			break
		}
	}
	if sessionCookie == nil {
		t.Fatal("OTP verification did not set a session cookie")
	}

	reportRequest, err := http.NewRequest(
		http.MethodGet,
		server.URL+"/@e2e@example.com/api/insights?workspace_id="+personalWorkspace.ID,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	reportRequest.AddCookie(sessionCookie)
	reportResponse, err := http.DefaultClient.Do(reportRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reportResponse.Body.Close() }()
	if reportResponse.StatusCode != http.StatusOK {
		t.Fatalf("default insights report status = %d", reportResponse.StatusCode)
	}
	var report tasks.InsightsReport
	if err := json.NewDecoder(reportResponse.Body).Decode(&report); err != nil {
		t.Fatal(err)
	}
	if report.Period.Preset != "7d" || !report.HistoryAvailable || report.Throughput < 1 ||
		report.CycleTaskCount < 1 || report.CycleMedianSeconds < 1 {
		t.Fatalf("new-user default insights report is empty or not 7d: %+v", report)
	}
	var dailyThroughput int64
	for _, day := range report.ThroughputByDay {
		dailyThroughput += day.ThroughputCount
	}
	if dailyThroughput != report.Throughput {
		t.Fatalf("daily throughput sum = %d; report total = %d", dailyThroughput, report.Throughput)
	}

	listRequest, err := http.NewRequest(
		http.MethodGet,
		server.URL+"/@e2e@example.com/api/tasks?workspace_id="+personalWorkspace.ID,
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	listRequest.AddCookie(sessionCookie)
	listResponse, err := http.DefaultClient.Do(listRequest)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listResponse.Body.Close() }()
	if listResponse.StatusCode != http.StatusOK {
		t.Fatalf("task list status = %d", listResponse.StatusCode)
	}
	var list struct {
		Tasks []tasks.Task `json:"tasks"`
	}
	if err := json.NewDecoder(listResponse.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Tasks) != 20 {
		t.Fatalf("tasks visible after signup = %d; want 20", len(list.Tasks))
	}
}
