package auth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/insights"
	"github.com/gatralaya/framework/internal/modules/plan"
	"github.com/gatralaya/framework/internal/modules/sprints"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
	"github.com/gatralaya/framework/internal/private/billing"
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

	runProductionLikeSignup := func(t *testing.T) {
		sent := stubOTPSender(t, false)
		t.Setenv("GATRA_DEV", "")
		t.Setenv("APP_ENV", "production")

		cfg := framework.Default()
		cfg.DatabaseURL = filepath.Join(t.TempDir(), "onboarding-integration.db")
		cfg.SessionSecret = "production-like-onboarding-secret"
		app, err := framework.New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = app.DB().Close() })
		t.Cleanup(func() { _ = app.TenantDatabases().Close(t.Context()) })

		previousCurrentUser := framework.CurrentUser
		previousResolveCurrentUser := framework.ResolveCurrentUser
		previousProvisionedHook := framework.UserProvisionedHook
		t.Cleanup(func() {
			framework.CurrentUser = previousCurrentUser
			framework.ResolveCurrentUser = previousResolveCurrentUser
			framework.UserProvisionedHook = previousProvisionedHook
		})

		billingService := billing.NewService(app.DB().DB, app.TenantDatabases())
		if err := billingService.EnsureSchema(context.Background()); err != nil {
			t.Fatal(err)
		}
		if err := billingService.SeedInitialGrant(context.Background()); err != nil {
			t.Fatal(err)
		}
		framework.UserProvisionedHook = billingService.GrantInitial

		Register(app)
		tasks.Register(app)
		workspaces.Register(app)
		sprints.Register(app)
		plan.Register(app)
		insights.Register(app)

		server := httptest.NewServer(app.Mux())
		defer server.Close()

		signUp := func(email string) (tasksStarterUser, *http.Cookie) {
			t.Helper()
			requestResponse, err := http.Post(
				server.URL+"/api/auth/otp/request",
				"application/json",
				strings.NewReader(`{"email":"`+email+`"}`),
			)
			if err != nil {
				t.Fatalf("request OTP for %s: %v", email, err)
			}
			defer func() { _ = requestResponse.Body.Close() }()
			if requestResponse.StatusCode != http.StatusOK {
				t.Fatalf("request OTP for %s status = %d", email, requestResponse.StatusCode)
			}
			var otpResponse map[string]any
			if err := json.NewDecoder(requestResponse.Body).Decode(&otpResponse); err != nil {
				t.Fatal(err)
			}
			if _, exposesDevCode := otpResponse["dev_code"]; exposesDevCode {
				t.Fatalf("production-like OTP response for %s exposed dev_code: %+v", email, otpResponse)
			}
			code := sent[email]
			if len(code) != 6 {
				t.Fatalf("OTP sender did not receive a code for %s", email)
			}

			verifyResponse, err := http.Post(
				server.URL+"/api/auth/otp/verify",
				"application/json",
				strings.NewReader(`{"email":"`+email+`","code":"`+code+`"}`),
			)
			if err != nil {
				t.Fatalf("verify OTP for %s: %v", email, err)
			}
			defer func() { _ = verifyResponse.Body.Close() }()
			if verifyResponse.StatusCode != http.StatusOK {
				t.Fatalf("verify OTP for %s status = %d", email, verifyResponse.StatusCode)
			}
			var verify struct {
				User tasksStarterUser `json:"user"`
			}
			if err := json.NewDecoder(verifyResponse.Body).Decode(&verify); err != nil {
				t.Fatal(err)
			}
			var sessionCookie *http.Cookie
			for _, cookie := range verifyResponse.Cookies() {
				if cookie.Name == "gatra_session" {
					sessionCookie = cookie
					break
				}
			}
			if verify.User.ID == "" || sessionCookie == nil {
				t.Fatalf("verify response for %s omitted user or session: user=%+v cookie=%v", email, verify.User, sessionCookie)
			}
			if !sessionCookie.Secure {
				t.Fatalf("production-like session cookie for %s is not Secure", email)
			}
			return verify.User, sessionCookie
		}

		call := func(method, path string, cookie *http.Cookie, lang string) (*http.Response, string) {
			t.Helper()
			request, err := http.NewRequest(method, server.URL+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			request.AddCookie(cookie)
			if lang != "" {
				request.AddCookie(&http.Cookie{Name: "gatra_lang", Value: lang})
			}
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatal(err)
			}
			body := new(strings.Builder)
			_, _ = io.Copy(body, response.Body)
			_ = response.Body.Close()
			return response, body.String()
		}

		owner, ownerCookie := signUp("first@example.test")
		other, otherCookie := signUp("second@example.test")
		if owner.ID == other.ID {
			t.Fatal("two production-like signups returned the same account ID")
		}

		tenantFor := func(userID string) (*framework.TenantHandle, *workspaces.Workspace, []sprints.Sprint, []tasks.Task) {
			t.Helper()
			tenant, err := app.TenantDatabases().Open(userID)
			if err != nil {
				t.Fatal(err)
			}
			personal, err := tasks.NewService(tasks.NewRepository(tenant.DB)).PersonalWorkspace(userID)
			if err != nil {
				tenant.Release()
				t.Fatal(err)
			}
			seededSprints, err := sprints.NewRepository(tenant.DB).List(context.Background(), personal.ID)
			if err != nil {
				tenant.Release()
				t.Fatal(err)
			}
			seededTasks, err := tasks.NewRepository(tenant.DB).ListTasks(userID)
			if err != nil {
				tenant.Release()
				t.Fatal(err)
			}
			return tenant, personal, seededSprints, seededTasks
		}

		ownerTenant, ownerWorkspace, ownerSprints, ownerTasks := tenantFor(owner.ID)
		defer ownerTenant.Release()
		otherTenant, otherWorkspace, otherSprints, otherTasks := tenantFor(other.ID)
		defer otherTenant.Release()
		for _, seed := range []struct {
			name      string
			workspace *workspaces.Workspace
			sprints   []sprints.Sprint
			tasks     []tasks.Task
		}{
			{name: "first", workspace: ownerWorkspace, sprints: ownerSprints, tasks: ownerTasks},
			{name: "second", workspace: otherWorkspace, sprints: otherSprints, tasks: otherTasks},
		} {
			if len(seed.tasks) != 20 || len(seed.sprints) != 5 {
				t.Fatalf("%s seed has %d tasks and %d sprints; want 20 and 5", seed.name, len(seed.tasks), len(seed.sprints))
			}
		}
		if ownerWorkspace.ID == otherWorkspace.ID {
			t.Fatalf("personal workspace ID is shared between tenants: %q", ownerWorkspace.ID)
		}

		for _, user := range []struct {
			id        string
			workspace *workspaces.Workspace
		}{
			{id: owner.ID, workspace: ownerWorkspace},
			{id: other.ID, workspace: otherWorkspace},
		} {
			usage, err := billingService.UsageForUser(context.Background(), user.id)
			if err != nil {
				t.Fatalf("read initial usage for %s: %v", user.id, err)
			}
			initialGrant, err := billingService.InitialGrant(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if usage.Balance.RemainingTokens != initialGrant ||
				usage.Balance.TotalGranted != initialGrant ||
				usage.Balance.TotalCharged != 0 {
				t.Fatalf("signup changed real billing balance for %s: %+v, initial grant %d",
					user.id, usage.Balance, initialGrant)
			}
			if len(usage.Workspaces) != 1 || usage.Workspaces[0].ID != user.workspace.ID ||
				usage.Workspaces[0].TotalRequests != 0 || usage.Workspaces[0].TotalTokens != 0 {
				t.Fatalf("signup created billable usage for %s: %+v", user.id, usage.Workspaces)
			}
		}

		for _, user := range []struct {
			id        string
			email     string
			cookie    *http.Cookie
			tenant    *framework.TenantHandle
			workspace *workspaces.Workspace
			sprints   []sprints.Sprint
		}{
			{id: owner.ID, email: "first@example.test", cookie: ownerCookie, tenant: ownerTenant, workspace: ownerWorkspace, sprints: ownerSprints},
			{id: other.ID, email: "second@example.test", cookie: otherCookie, tenant: otherTenant, workspace: otherWorkspace, sprints: otherSprints},
		} {
			scope := "/@" + user.email
			pending, body := call(http.MethodGet,
				scope+"/api/insights?workspace_id="+user.workspace.ID, user.cookie, "")
			if pending.StatusCode != http.StatusOK {
				t.Fatalf("pending report for %s status = %d body=%s", user.id, pending.StatusCode, body)
			}
			var pendingReport tasks.InsightsReport
			if err := json.Unmarshal([]byte(body), &pendingReport); err != nil {
				t.Fatal(err)
			}
			if !pendingReport.HistoryAvailable || !pendingReport.IncludesSyntheticStarterActivity ||
				pendingReport.Throughput < 1 {
				t.Fatalf("signup seed for %s should be projected before provisioning completes: %+v", user.id, pendingReport)
			}

			caughtUp, body := call(http.MethodGet,
				scope+"/api/insights?workspace_id="+user.workspace.ID, user.cookie, "")
			if caughtUp.StatusCode != http.StatusOK {
				t.Fatalf("caught-up report for %s status = %d body=%s", user.id, caughtUp.StatusCode, body)
			}
			var report tasks.InsightsReport
			if err := json.Unmarshal([]byte(body), &report); err != nil {
				t.Fatal(err)
			}
			if !report.HistoryAvailable || !report.IncludesSyntheticStarterActivity ||
				report.Throughput < 1 || report.CycleTaskCount < 1 {
				t.Fatalf("caught-up report for %s is incomplete or undisclosed: %+v", user.id, report)
			}

			excluded, body := call(http.MethodGet,
				scope+"/api/insights?workspace_id="+user.workspace.ID+"&preset=custom&start=2000-01-01&end=2000-01-02",
				user.cookie, "")
			if excluded.StatusCode != http.StatusOK {
				t.Fatalf("excluded report for %s status = %d body=%s", user.id, excluded.StatusCode, body)
			}
			var excludedReport tasks.InsightsReport
			if err := json.Unmarshal([]byte(body), &excludedReport); err != nil {
				t.Fatal(err)
			}
			if excludedReport.IncludesSyntheticStarterActivity {
				t.Fatalf("excluded period for %s disclosed synthetic data: %+v", user.id, excludedReport)
			}

			completedSprint := user.sprints[2]
			chartStart := time.Now().UTC().AddDate(0, 0, -7).Format(time.DateOnly)
			chartEnd := time.Now().UTC().Format(time.DateOnly)
			chart, body := call(http.MethodGet,
				scope+"/api/insights/sprints/"+completedSprint.ID+"/chart?workspace_id="+user.workspace.ID+
					"&start_date="+chartStart+"&end_date="+chartEnd,
				user.cookie, "")
			if chart.StatusCode != http.StatusOK {
				t.Fatalf("seeded chart for %s status = %d body=%s", user.id, chart.StatusCode, body)
			}
			var chartReport insights.SprintChartReport
			if err := json.Unmarshal([]byte(body), &chartReport); err != nil {
				t.Fatal(err)
			}
			if chartReport.Sprint.ID != completedSprint.ID || !chartReport.HistoryAvailable ||
				!chartReport.IncludesSyntheticStarterActivity || len(chartReport.Points) == 0 {
				t.Fatalf("seeded chart for %s is unavailable or undisclosed: %+v", user.id, chartReport)
			}

			today := time.Now().UTC().Format(time.DateOnly)
			completedSprintCharts := 0
			for _, sprint := range user.sprints {
				if sprint.EndDate == nil || *sprint.EndDate >= today ||
					sprint.StartDate == nil {
					continue
				}
				pastChart, body := call(http.MethodGet,
					scope+"/api/insights/sprints/"+sprint.ID+"/chart?workspace_id="+user.workspace.ID+
						"&start_date="+*sprint.StartDate+"&end_date="+*sprint.EndDate,
					user.cookie, "")
				if pastChart.StatusCode != http.StatusOK {
					t.Fatalf("past seeded chart for %s status = %d body=%s", user.id, pastChart.StatusCode, body)
				}
				var pastChartReport insights.SprintChartReport
				if err := json.Unmarshal([]byte(body), &pastChartReport); err != nil {
					t.Fatal(err)
				}
				hasCompletion := false
				for _, point := range pastChartReport.Points {
					if point.Completed != nil && *point.Completed > 0 {
						hasCompletion = true
					}
				}
				if pastChartReport.Sprint.ID != sprint.ID || !pastChartReport.HistoryAvailable ||
					!pastChartReport.IncludesSyntheticStarterActivity || !hasCompletion {
					t.Fatalf("past seeded chart for %s is incomplete: %+v", user.id, pastChartReport)
				}
				completedSprintCharts++
			}
			if completedSprintCharts != 2 {
				t.Fatalf("signup seed for %s has %d completed sprint charts; want 2", user.id, completedSprintCharts)
			}

			velocity, body := call(http.MethodGet,
				scope+"/api/insights/velocity?workspace_id="+user.workspace.ID, user.cookie, "")
			if velocity.StatusCode != http.StatusOK {
				t.Fatalf("seeded velocity for %s status = %d body=%s", user.id, velocity.StatusCode, body)
			}
			var velocityReport insights.VelocityReport
			if err := json.Unmarshal([]byte(body), &velocityReport); err != nil {
				t.Fatal(err)
			}
			projectedCompletedSprints := 0
			hasUnavailableFutureSprint := false
			for _, point := range velocityReport.Points {
				if point.Sprint.EndDate != nil && *point.Sprint.EndDate < today &&
					point.HistoryAvailable && point.Velocity != nil && *point.Velocity > 0 {
					projectedCompletedSprints++
				}
				if point.Sprint.StartDate != nil && *point.Sprint.StartDate > today &&
					!point.HistoryAvailable && point.Velocity == nil {
					hasUnavailableFutureSprint = true
				}
			}
			if velocityReport.WorkspaceID != user.workspace.ID ||
				projectedCompletedSprints != 2 || !hasUnavailableFutureSprint {
				t.Fatalf("seeded velocity for %s is not tenant-scoped or disclosed: %+v", user.id, velocityReport)
			}

			for _, lang := range []string{"id", "en"} {
				for _, page := range []string{
					"/workspaces", "/tasks?view=board", "/tasks?view=list", "/tasks?view=archive",
					"/sprints", "/plan", "/insights", "/insights/velocity", "/insights/sprints/burndown",
				} {
					response, pageBody := call(http.MethodGet, scope+page, user.cookie, lang)
					if response.StatusCode != http.StatusOK || !strings.Contains(pageBody, `"lang":"`+lang+`"`) {
						t.Fatalf("%s private page %s locale %s status/body invalid: %d %s",
							user.id, page, lang, response.StatusCode, pageBody)
					}
				}
			}
		}

		crossTenantTasks, body := call(http.MethodGet,
			"/@second@example.test/api/tasks?workspace_id="+ownerWorkspace.ID, otherCookie, "")
		if crossTenantTasks.StatusCode != http.StatusForbidden && crossTenantTasks.StatusCode != http.StatusNotFound {
			t.Fatalf("second tenant read first tenant tasks status = %d body=%s", crossTenantTasks.StatusCode, body)
		}
		crossTenantReport, body := call(http.MethodGet,
			"/@second@example.test/api/insights?workspace_id="+ownerWorkspace.ID, otherCookie, "")
		if crossTenantReport.StatusCode != http.StatusForbidden && crossTenantReport.StatusCode != http.StatusNotFound {
			t.Fatalf("second tenant read first tenant report status = %d body=%s", crossTenantReport.StatusCode, body)
		}
	}

	t.Run("production-like-signup-reports-and-isolation", runProductionLikeSignup)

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
	if assigned < 4 || backlog != 1 {
		t.Fatalf("starter active distribution = %d sprint, %d backlog; want at least 4 sprint and 1 backlog", assigned, backlog)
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
