function trim(value) {
  sub(/^[[:space:]]+/, "", value)
  sub(/[[:space:]]+$/, "", value)
  return value
}

function fail(message) {
  print message > "/dev/stderr"
  failed = 1
}

function put(key, line) {
  if (!(key in values)) order[++count] = key
  values[key] = line
}

function is_empty_secret(value, normalized) {
  normalized = trim(value)
  if ((normalized ~ /^".*"$/) || (normalized ~ /^'.*'$/)) {
    normalized = substr(normalized, 2, length(normalized) - 2)
    normalized = trim(normalized)
  }
  return normalized == ""
}

function add_line(line, separator, key, value) {
  line = trim(line)
  if (line == "" || line ~ /^#/) return

  separator = index(line, "=")
  if (separator < 2) {
    fail("Invalid environment entry; expected KEY=value.")
    return
  }
  key = substr(line, 1, separator - 1)
  value = substr(line, separator + 1)
  if (key !~ /^[A-Za-z_][A-Za-z0-9_]*$/) {
    fail("Invalid environment key.")
    return
  }
  if (!(key in allowed)) {
    fail("Unsupported production runtime setting: " key)
    return
  }
  if (key == "SESSION_SECRET" && is_empty_secret(value)) {
    fail("SESSION_SECRET in .env.prod must not be empty.")
    return
  }
  if (key == "SESSION_SECRET") has_session_secret = 1
  put(key, line)
}

function read_prod_file(path, line) {
  while ((getline line < path) > 0) add_line(line)
  close(path)
}

BEGIN {
  allowed["SESSION_SECRET"] = 1
  allowed["READ_TIMEOUT"] = 1
  allowed["WRITE_TIMEOUT"] = 1
  allowed["IDLE_TIMEOUT"] = 1
  allowed["OTP_TTL"] = 1
  allowed["OTP_RESEND_COOLDOWN"] = 1
  allowed["OTP_MAX_ATTEMPTS"] = 1
  allowed["PLATFORM_ADMIN_EMAILS"] = 1
  allowed["SCHEDULER_ENABLED"] = 1
  allowed["SCHEDULER_POLL_INTERVAL"] = 1
  allowed["SCHEDULER_MAX_WORKERS"] = 1
  allowed["JOBS_ENABLED"] = 1
  allowed["JOBS_MAX_WORKERS"] = 1
  allowed["JOBS_POLL_INTERVAL"] = 1
  allowed["JOBS_DEFAULT_TIMEOUT"] = 1
  allowed["JOBS_MAX_RETRIES"] = 1
  allowed["JOBS_BACKOFF"] = 1
  allowed["MAILER_ENABLED"] = 1
  allowed["MAILER_PROVIDER"] = 1
  allowed["MAILER_FROM"] = 1
  allowed["MAILER_SMTP_HOST"] = 1
  allowed["MAILER_SMTP_PORT"] = 1
  allowed["MAILER_SMTP_USER"] = 1
  allowed["MAILER_SMTP_PASS"] = 1
  allowed["MAILER_SMTP_TLS_REQUIRED"] = 1
  allowed["MAILER_MAX_WORKERS"] = 1
  allowed["MAILER_RATE_PER_MIN"] = 1
  allowed["WHATSAPP_DB_PATH"] = 1
  allowed["GATRA_USER_DB_MASTER_KEY"] = 1

  if (validate_only) {
    read_prod_file(prod_file)
    if (!has_session_secret) fail("SESSION_SECRET is required in .env.prod.")
    if (failed) exit 2
    exit 0
  }

  put("APP_ENV", "APP_ENV=production")
  put("PORT", "PORT=" port)
  put("DATABASE_URL", "DATABASE_URL=" data_dir "/app.db")
  put("BASE_URL", "BASE_URL=" base_url)
  if (config_file != "") put("CONFIG_FILE", "CONFIG_FILE=" config_file)

  read_prod_file(prod_file)
  if (!has_session_secret) fail("SESSION_SECRET is required in .env.prod.")
  if (failed) exit 2
  put("USER_DATABASE_DIR", "USER_DATABASE_DIR=" data_dir "/users")

  for (i = 1; i <= count; i++) print values[order[i]]
}
