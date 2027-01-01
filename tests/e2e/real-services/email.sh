email_env() { printf 'EMAIL_ADDRESS=%s\nEMAIL_PASSWORD=secret\nSMTP_HOST=localhost:3025\nIMAP_HOST=localhost\nIMAP_PORT=3143\n' "$2" > "$1/.env"; }
email_send_case() {
  local d=$1; wf "$d" mailsend mail; email_env "$d" ann@example.com
  mkdir -p "$d/data"; printf '%%PDF-1.4 test\n' > "$d/data/invoice.pdf"
  cat > "$d/resources/mail.yaml" <<'Y'
actionId: mail
component:
  name: email_send
  with:
    to: ann@example.com, bob@example.com
    subject: Your invoice 12
    html: "<p>Thank you for your order.</p>"
    attachments: [data/invoice.pdf]
Y
}
# email_read_case DIR WITH-YAML-LINES
email_read_case() {
  local d=$1; wf "$d" mailread emails; email_env "$d" ann@example.com
  { printf 'actionId: emails\ncomponent:\n  name: email_read\n  with:\n'; printf '%s\n' "$2" | sed 's/^/    /'; } > "$d/resources/emails.yaml"
}
