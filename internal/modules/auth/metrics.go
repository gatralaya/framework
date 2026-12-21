package auth

import (
	"time"

	"github.com/gatralaya/framework/internal/framework/metrics"
)

var (
	otpRequestTotal = metrics.Default().Counter(
		"gatra_auth_otp_requests_total", "jumlah request penerbitan OTP", "result")
	otpRequestDuration = metrics.Default().Histogram(
		"gatra_auth_otp_request_duration_seconds", "latensi request OTP",
		[]float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5}, "result")
	otpVerifyTotal = metrics.Default().Counter(
		"gatra_auth_otp_verifications_total", "jumlah verifikasi OTP", "result")
	otpVerifyDuration = metrics.Default().Histogram(
		"gatra_auth_otp_verify_duration_seconds", "latensi verifikasi OTP",
		[]float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5}, "result")
	sessionLookupTotal = metrics.Default().Counter(
		"gatra_auth_session_lookups_total", "jumlah lookup akun untuk validasi sesi", "result")
	sessionLookupDuration = metrics.Default().Histogram(
		"gatra_auth_session_lookup_duration_seconds", "latensi lookup sesi",
		[]float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1}, "result")
	provisioningTotal = metrics.Default().Counter(
		"gatra_auth_provisioning_total", "jumlah provisioning user dan tenant", "result")
	provisioningDuration = metrics.Default().Histogram(
		"gatra_auth_provisioning_duration_seconds", "latensi provisioning user dan tenant",
		[]float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10}, "result")
	otpCleanupTotal = metrics.Default().Counter(
		"gatra_auth_otp_cleanup_total", "jumlah pekerjaan pembersihan OTP", "result")
	otpDeliveryEnqueueTotal = metrics.Default().Counter(
		"gatra_auth_otp_delivery_enqueue_total", "jumlah enqueue pengiriman OTP", "channel", "result")
	otpDeliveryFallbackTotal = metrics.Default().Counter(
		"gatra_auth_otp_delivery_fallback_total", "jumlah fallback sinkron pengiriman OTP", "channel", "result")
	otpDeliveryWorkerTotal = metrics.Default().Counter(
		"gatra_auth_otp_delivery_worker_total", "jumlah hasil worker pengiriman OTP", "channel", "result")
)

func recordDuration(histogram *metrics.HistogramVec, result string, started time.Time) {
	histogram.With(result).Observe(time.Since(started).Seconds())
}
