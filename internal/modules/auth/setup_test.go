package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
)

type whatsappOTPSpy struct {
	sent []struct{ phone, code string }
}

func stubWhatsAppOTP(t *testing.T) *whatsappOTPSpy {
	t.Helper()
	spy := &whatsappOTPSpy{}
	prevAvailable := whatsappOTPAvailable
	prevPaired := whatsappOTPPaired
	prevAllow := allowWhatsAppOTPSend
	prevSend := sendWhatsAppOTP
	prevLink := linkWhatsAppPhone
	whatsappOTPAvailable = func() bool { return true }
	whatsappOTPPaired = func() bool { return true }
	allowWhatsAppOTPSend = func(string) bool { return true }
	sendWhatsAppOTP = func(_ context.Context, phone, code string) error {
		spy.sent = append(spy.sent, struct{ phone, code string }{phone, code})
		return nil
	}
	linkWhatsAppPhone = func(string, string) {}
	t.Cleanup(func() {
		whatsappOTPAvailable = prevAvailable
		whatsappOTPPaired = prevPaired
		allowWhatsAppOTPSend = prevAllow
		sendWhatsAppOTP = prevSend
		linkWhatsAppPhone = prevLink
	})
	return spy
}

func setupDevEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("GATRA_DEV", "1")
	t.Setenv("JOBS_ENABLED", "false")
	t.Setenv("MAILER_ENABLED", "false")
	t.Setenv("MAILER_PROVIDER", "log")
}

func TestSetupSendsWhatsAppOTPAndCreatesAccountOnlyAfterVerification(t *testing.T) {
	sentEmail := stubOTPSender(t, false)
	setupDevEnv(t)
	spy := stubWhatsAppOTP(t)
	repo := NewRepository(testDB(t))
	service := NewService(repo, "setup-secret")

	req := SetupRequest{Username: "Budi", Phone: "+62 812-3456-7890", Email: "budi@example.com"}
	_, devCode, retryAfter, err := service.Setup(req, "id")
	if err != nil || retryAfter != 0 || len(devCode) != 6 {
		t.Fatalf("Setup: code=%q retry=%d err=%v", devCode, retryAfter, err)
	}
	if len(spy.sent) != 1 || spy.sent[0].phone != "6281234567890" || spy.sent[0].code != devCode {
		t.Fatalf("OTP WhatsApp tidak terkirim dengan benar: %+v", spy.sent)
	}
	if sentEmail["budi@example.com"] != devCode {
		t.Fatalf("OTP email cadangan tidak cocok: %+v", sentEmail)
	}
	user, err := repo.GetUserByIdentifier("budi")
	if err != nil || user != nil {
		t.Fatalf("setup sebelum verifikasi tidak boleh membuat user: user=%+v err=%v", user, err)
	}

	if _, _, err := service.VerifyOTPAndLogin("budi", "000000", "id"); !errors.Is(err, ErrOTPInvalid) {
		t.Fatalf("kode salah = %v, harap ErrOTPInvalid", err)
	}
	if user, err := repo.GetUserByIdentifier("budi"); err != nil || user != nil {
		t.Fatalf("kode salah tidak boleh membuat user: user=%+v err=%v", user, err)
	}

	_, res, err := service.VerifyOTPAndLogin("BUDI", devCode, "id")
	if err != nil {
		t.Fatalf("verifikasi setup: %v", err)
	}
	if res.User.Email != "budi@example.com" || res.Token == "" {
		t.Fatalf("respons auth tidak lengkap: %+v", res)
	}
	contacts, err := repo.GetUserIdentifiers(res.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if contacts["username"] != "budi" || contacts["phone"] != "6281234567890" || contacts["email"] != "budi@example.com" {
		t.Fatalf("identitas tersimpan tidak lengkap: %+v", contacts)
	}
	if _, _, err := service.VerifyOTPAndLogin("budi", devCode, "id"); !errors.Is(err, ErrOTPExpired) {
		t.Fatalf("OTP dipakai kedua kali = %v, harap ErrOTPExpired", err)
	}
}

func TestSetupRejectsInvalidAndTakenIdentifiers(t *testing.T) {
	setupDevEnv(t)
	stubWhatsAppOTP(t)
	repo := NewRepository(testDB(t))
	service := NewService(repo, "setup-secret")

	cases := []struct {
		name string
		req  SetupRequest
		want error
	}{
		{"username pendek", SetupRequest{Username: "ab", Phone: "6281234567890"}, ErrInvalidUsername},
		{"username spasi", SetupRequest{Username: "budi salah", Phone: "6281234567890"}, ErrInvalidUsername},
		{"phone pendek", SetupRequest{Username: "budi", Phone: "12345"}, ErrInvalidPhone},
		{"email invalid", SetupRequest{Username: "budi", Phone: "6281234567890", Email: "bukan-email"}, ErrInvalidEmail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := service.Setup(tc.req, "id"); !errors.Is(err, tc.want) {
				t.Fatalf("Setup err = %v, want %v", err, tc.want)
			}
		})
	}

	_, existing, _, err := service.Setup(SetupRequest{Username: "budi", Phone: "6281234567890"}, "id")
	if err != nil || existing == "" {
		t.Fatalf("setup pertama: code=%q err=%v", existing, err)
	}
	if _, _, err := service.VerifyOTPAndLogin("budi", existing, "id"); err != nil {
		t.Fatalf("verifikasi: %v", err)
	}
	if _, _, _, err := service.Setup(SetupRequest{Username: "budi", Phone: "6289999999999"}, "id"); !errors.Is(err, ErrIdentifierTaken) {
		t.Fatalf("username dipakai ulang = %v, want ErrIdentifierTaken", err)
	}
	if _, _, _, err := service.Setup(SetupRequest{Username: "budi2", Phone: "6281234567890"}, "id"); !errors.Is(err, ErrIdentifierTaken) {
		t.Fatalf("phone dipakai ulang = %v, want ErrIdentifierTaken", err)
	}
}

func TestLoginRequiresRegisteredUserAndUsesSetupContacts(t *testing.T) {
	stubOTPSender(t, false)
	setupDevEnv(t)
	spy := stubWhatsAppOTP(t)
	repo := NewRepository(testDB(t))
	service := NewService(repo, "login-secret")

	for _, identifier := range []string{"budi@example.com", "6281234567890", "budi"} {
		if _, _, _, err := service.RequestOTP(identifier, "id"); !errors.Is(err, ErrUserNotRegistered) {
			t.Fatalf("RequestOTP(%q) = %v, want ErrUserNotRegistered", identifier, err)
		}
	}

	_, code, _, err := service.Setup(SetupRequest{Username: "budi", Phone: "6281234567890", Email: "budi@example.com"}, "id")
	if err != nil {
		t.Fatalf("Setup: %v", err)
	}
	if _, _, err := service.VerifyOTPAndLogin("budi", code, "id"); err != nil {
		t.Fatalf("Verify setup: %v", err)
	}
	// Di luar mode dev, OTP login dikirim ke kontak WhatsApp yang tersimpan.
	t.Setenv("GATRA_DEV", "")

	_, devCode, _, err := service.RequestOTP("budi", "id")
	if err != nil || devCode != "" {
		t.Fatalf("RequestOTP(username) = %q err=%v", devCode, err)
	}
	if len(spy.sent) != 2 {
		t.Fatalf("OTP login tidak dikirim ke WhatsApp: %+v", spy.sent)
	}
	loginCode := spy.sent[1].code
	_, res, err := service.VerifyOTPAndLogin("budi", loginCode, "id")
	if err != nil || res.Token == "" {
		t.Fatalf("Verify login: res=%+v err=%v", res, err)
	}
}

func TestSetupHTTPFlowRequiresVerificationBeforeSession(t *testing.T) {
	stubOTPSender(t, false)
	setupDevEnv(t)
	stubWhatsAppOTP(t)
	repo := NewRepository(testDB(t))
	handler := NewHandler(NewService(repo, "handler-secret"))

	setupBody, _ := json.Marshal(SetupRequest{Username: "budi", Phone: "6281234567890"})
	setupReq := httptest.NewRequest(http.MethodPost, "/api/auth/setup", strings.NewReader(string(setupBody)))
	setupRec := httptest.NewRecorder()
	handler.setup(setupRec, setupReq)
	if setupRec.Code != http.StatusOK {
		t.Fatalf("setup status = %d body=%s", setupRec.Code, setupRec.Body.String())
	}
	var setupResp struct {
		OK      bool   `json:"ok"`
		DevCode string `json:"dev_code"`
	}
	if err := json.Unmarshal(setupRec.Body.Bytes(), &setupResp); err != nil {
		t.Fatal(err)
	}
	if len(setupResp.DevCode) != 6 || len(setupRec.Result().Cookies()) != 0 {
		t.Fatalf("setup harus mengembalikan dev_code tanpa session cookie: body=%s cookies=%v", setupRec.Body.String(), setupRec.Result().Cookies())
	}

	verifyBody, _ := json.Marshal(OTPVerifyRequest{Username: "budi", Code: setupResp.DevCode})
	verifyReq := httptest.NewRequest(http.MethodPost, "/api/auth/otp/verify", strings.NewReader(string(verifyBody)))
	verifyRec := httptest.NewRecorder()
	handler.verifyOTP(verifyRec, verifyReq)
	if verifyRec.Code != http.StatusOK || len(verifyRec.Result().Cookies()) == 0 {
		t.Fatalf("verify status = %d cookies=%d body=%s", verifyRec.Code, len(verifyRec.Result().Cookies()), verifyRec.Body.String())
	}

	unregistered := httptest.NewRequest(http.MethodPost, "/api/auth/otp/request", strings.NewReader(`{"email":"belum@example.com"}`))
	unregisteredRec := httptest.NewRecorder()
	handler.requestOTP(unregisteredRec, unregistered)
	if unregisteredRec.Code != http.StatusBadRequest {
		t.Fatalf("user belum terdaftar status = %d body=%s", unregisteredRec.Code, unregisteredRec.Body.String())
	}
	var errResp map[string]string
	_ = json.Unmarshal(unregisteredRec.Body.Bytes(), &errResp)
	if errResp["error"] != framework.T("id", "err.user_not_registered") {
		t.Fatalf("pesan error = %q", errResp["error"])
	}
}

func TestSetupUsesMockWhatsAppDeliveryInDevWithoutPairing(t *testing.T) {
	stubOTPSender(t, false)
	setupDevEnv(t)
	prevAvailable := whatsappOTPAvailable
	prevPaired := whatsappOTPPaired
	prevAllow := allowWhatsAppOTPSend
	prevMock := mockWhatsAppDelivery
	whatsappOTPAvailable = func() bool { return true }
	whatsappOTPPaired = func() bool { return false }
	allowWhatsAppOTPSend = func(string) bool { return true }
	var mocked []struct{ phone, code string }
	mockWhatsAppDelivery = func(phone, code string) {
		mocked = append(mocked, struct{ phone, code string }{phone, code})
	}
	t.Cleanup(func() {
		whatsappOTPAvailable = prevAvailable
		whatsappOTPPaired = prevPaired
		allowWhatsAppOTPSend = prevAllow
		mockWhatsAppDelivery = prevMock
	})

	repo := NewRepository(testDB(t))
	service := NewService(repo, "mock-secret")
	_, code, _, err := service.Setup(SetupRequest{Username: "budi", Phone: "0812-3456-7890"}, "id")
	if err != nil || len(code) != 6 {
		t.Fatalf("Setup: code=%q err=%v", code, err)
	}
	if len(mocked) != 1 || mocked[0].phone != "6281234567890" || mocked[0].code != code {
		t.Fatalf("mock WhatsApp tidak dipanggil: %+v", mocked)
	}
	_, res, err := service.VerifyOTPAndLogin("budi", code, "id")
	if err != nil || res.Token == "" {
		t.Fatalf("verifikasi: res=%+v err=%v", res, err)
	}
}

func TestIsPhoneAcceptsPlusPrefixAndSeparators(t *testing.T) {
	for _, value := range []string{"+62 812-3456-7890", "081234567890", "6281234567890"} {
		if !isPhone(value) {
			t.Fatalf("isPhone(%q) = false, want true", value)
		}
	}
	for _, value := range []string{"budi", "budi@example.com", ""} {
		if isPhone(value) {
			t.Fatalf("isPhone(%q) = true, want false", value)
		}
	}
}

func TestLoginInDevWithPairedWhatsAppStillSendsOTPToWhatsApp(t *testing.T) {
	stubOTPSender(t, false)
	setupDevEnv(t)
	spy := stubWhatsAppOTP(t)
	repo := NewRepository(testDB(t))
	user, err := repo.EnsureUserWithProvisioning("user-id", "budi@example.com", "now", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.StoreUserIdentifiers(user.ID, "budi", "6281234567890", "budi@example.com"); err != nil {
		t.Fatal(err)
	}
	service := NewService(repo, "login-secret")

	_, code, _, err := service.RequestOTP("budi", "id")
	if err != nil || len(code) != 6 {
		t.Fatalf("RequestOTP: code=%q err=%v", code, err)
	}
	if len(spy.sent) != 1 || spy.sent[0].phone != "6281234567890" || spy.sent[0].code != code {
		t.Fatalf("OTP login tidak terkirim ke WhatsApp saat dev ter-pair: %+v", spy.sent)
	}
	_, res, err := service.VerifyOTPAndLogin("budi", code, "id")
	if err != nil || res.Token == "" {
		t.Fatalf("VerifyOTPAndLogin: res=%+v err=%v", res, err)
	}
}

func TestSeedPlatformAdminsRegistersAdminOnceAndAllowsLogin(t *testing.T) {
	stubOTPSender(t, false)
	setupDevEnv(t)
	t.Setenv("PLATFORM_ADMIN_EMAILS", "root@gatralaya.com")
	repo := NewRepository(testDB(t))
	service := NewService(repo, "seed-secret")

	if err := service.SeedPlatformAdmins(); err != nil {
		t.Fatalf("SeedPlatformAdmins: %v", err)
	}
	admin, err := repo.GetUserByIdentifier("admin")
	if err != nil || admin == nil {
		t.Fatalf("username admin belum terdaftar: user=%+v err=%v", admin, err)
	}
	if admin.Email != "root@gatralaya.com" {
		t.Fatalf("email admin = %q, want root@gatralaya.com", admin.Email)
	}
	byEmail, err := repo.GetUserByIdentifier("root@gatralaya.com")
	if err != nil || byEmail == nil || byEmail.ID != admin.ID {
		t.Fatalf("identifier email admin tidak cocok: user=%+v err=%v", byEmail, err)
	}

	state, err := repo.GetProvisioning(admin.ID)
	if err != nil || state == nil || state.Step != ProvisionStepSeeded || state.Status != ProvisionStatusComplete {
		t.Fatalf("provisioning admin tidak selesai: state=%+v err=%v", state, err)
	}
	var taskCount int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM task_items`).Scan(&taskCount); err != nil {
		t.Fatalf("hitung tasks: %v", err)
	}

	// Pemanggilan ulang saat aplikasi dinyalakan lagi tidak boleh meng-inject ulang.
	if err := service.SeedPlatformAdmins(); err != nil {
		t.Fatalf("SeedPlatformAdmins kedua: %v", err)
	}
	again, err := repo.GetUserByIdentifier("admin")
	if err != nil || again == nil || again.ID != admin.ID {
		t.Fatalf("seed kedua mengubah akun admin: user=%+v err=%v", again, err)
	}
	var taskCountAfter int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM task_items`).Scan(&taskCountAfter); err != nil {
		t.Fatalf("hitung tasks setelah seed kedua: %v", err)
	}
	if taskCountAfter != taskCount {
		t.Fatalf("seed kedua meng-inject ulang data awal: tasks %d -> %d", taskCount, taskCountAfter)
	}

	_, code, _, err := service.RequestOTP("admin", "id")
	if err != nil || len(code) != 6 {
		t.Fatalf("RequestOTP(admin): code=%q err=%v", code, err)
	}
	_, res, err := service.VerifyOTPAndLogin("admin", code, "id")
	if err != nil || res.Token == "" || res.User.ID != admin.ID {
		t.Fatalf("VerifyOTPAndLogin(admin): res=%+v err=%v", res, err)
	}
}

func TestStoredIdentifiersCoverAllSetupContacts(t *testing.T) {
	repo := NewRepository(testDB(t))
	user, err := repo.EnsureUserWithProvisioning("user-id", "budi@example.com", "now", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.StoreUserIdentifiers(user.ID, "budi", "+62 812-3456-7890", "budi@example.com"); err != nil {
		t.Fatal(err)
	}
	for _, identifier := range []string{"budi", "6281234567890", "budi@example.com"} {
		found, err := repo.GetUserByIdentifier(identifier)
		if err != nil || found == nil || found.ID != user.ID {
			t.Fatalf("GetUserByIdentifier(%q) = %+v err=%v", identifier, found, err)
		}
	}
	if _, err := repo.store.Get(context.Background(), collectionstore.OTPCollection, "budi"); err == nil {
		t.Fatal("tidak ada OTP yang seharusnya tersimpan")
	}
}
