# Only for disposable website acceptance servers.
configure_acceptance_owner() {
  export SUPERSO_TEST_OWNER_CODE="$(openssl rand -hex 32)"
  export SUPER_ADMIN_SETUP_SHA256="$(printf '%s' "$SUPERSO_TEST_OWNER_CODE" | openssl dgst -sha256 | awk '{print $NF}')"
}
provision_acceptance_owner() {
  export SUPERSO_TEST_OWNER_EMAIL="acceptance_owner_$(date +%s)_$$@example.test"
  export SUPERSO_TEST_OWNER_PASSWORD="$(openssl rand -hex 24)"
  SUPERSO_TEST_OWNER_BASE="$1" node <<'JS'
const e = process.env;
fetch(e.SUPERSO_TEST_OWNER_BASE + '/api/v1/admin/setup', {
  method: 'POST', headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({email:e.SUPERSO_TEST_OWNER_EMAIL,password:e.SUPERSO_TEST_OWNER_PASSWORD,
    confirm_password:e.SUPERSO_TEST_OWNER_PASSWORD,setup_code:e.SUPERSO_TEST_OWNER_CODE,
    full_name:'Disposable Acceptance Owner',username:'acceptance_owner',phone:'+254700000009'}),
}).then(r=>{if(r.status!==201)throw Error('Disposable owner setup failed: '+r.status);})
.catch(e=>{console.error(e.message);process.exitCode=1;});
JS
}
