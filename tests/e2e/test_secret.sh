#!/usr/bin/env bash
# E2E: kdeps secret keeps secrets in an age vault; a workflow reads them
# with secret('NAME'): the project vault, then secrets: in
# ~/.kdeps/config.yaml, then ~/.kdeps/secrets.age.

set -uo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/common.sh"

echo "Testing kdeps secret and secret()..."

SEC_DIR=$(mktemp -d)
SEC_HOME="$SEC_DIR/home"
SEC_PROJ="$SEC_DIR/proj"
mkdir -p "$SEC_HOME" "$SEC_PROJ/resources"

sec() {
    (cd "$SEC_PROJ" && HOME="$SEC_HOME" USERPROFILE="$(to_native_path "$SEC_HOME")" \
        KDEPS_VAULT_PASSWORD="${SEC_PW-e2e-pw}" "$KDEPS_BIN" "$@")
}

# Global vault: no workflow.yaml in the folder yet.
OUT=$(printf 'from-global' | sec secret set shared 2>&1)
OUT2=$(printf 'only-global' | sec secret set db.pass 2>&1)
if output_grep "Saved shared in .*home" "$OUT" && output_grep "Saved db.pass" "$OUT2" \
    && [ -f "$SEC_HOME/.kdeps/secrets.age" ]; then
    test_passed "secret set writes ~/.kdeps/secrets.age"
else
    test_failed "secret set global" "$OUT $OUT2"
fi

if ! grep -q "from-global" "$SEC_HOME/.kdeps/secrets.age" && grep -q "age-encryption.org" "$SEC_HOME/.kdeps/secrets.age"; then
    test_passed "secret vault is encrypted"
else
    test_failed "secret vault is encrypted" "plaintext found in the vault"
fi

cat > "$SEC_PROJ/workflow.yaml" <<'YAML'
apiVersion: kdeps.io/v1
kind: Workflow
metadata:
  name: secret-e2e
  version: "1.0.0"
  targetActionId: response
YAML
cat > "$SEC_PROJ/resources/response.yaml" <<'YAML'
actionId: response
name: Response
apiResponse:
  success: true
  response:
    shared: "{{ secret('shared') }}"
    db: "{{ secret('db.pass') }}"
YAML

# Project vault: the folder now holds workflow.yaml.
OUT=$(printf 'from-project' | sec secret set shared 2>&1)
if output_grep "Saved shared in secrets.age" "$OUT" && [ -f "$SEC_PROJ/secrets.age" ]; then
    test_passed "secret set next to workflow.yaml writes the project vault"
else
    test_failed "secret set project" "$OUT"
fi

OUT=$(sec secret list 2>&1)
if output_grep "shared" "$OUT" && ! output_grep "from-project" "$OUT"; then
    test_passed "secret list shows names, not values"
else
    test_failed "secret list" "$OUT"
fi

OUT=$(sec run workflow.yaml 2>&1)
if output_grep '"shared": "from-project"' "$OUT" && output_grep '"db": "only-global"' "$OUT"; then
    test_passed "secret() reads the project vault, then the global vault"
else
    test_failed "secret() in a workflow" "$OUT"
fi

OUT=$(SEC_PW="" sec run workflow.yaml </dev/null 2>&1)
if output_grep "vault is locked" "$OUT"; then
    test_passed "secret() with no password says the vault is locked"
else
    test_failed "secret() locked vault" "$OUT"
fi

# secrets: in config.yaml (here the file KDEPS_CONFIG_PATH names) answer
# secret('NAME') with no vault password; a locked machine vault is passed over.
SEC_PROJ2="$SEC_DIR/proj2"
mkdir -p "$SEC_PROJ2/resources"
sed 's/secret-e2e/secret-cfg-e2e/' "$SEC_PROJ/workflow.yaml" > "$SEC_PROJ2/workflow.yaml"
cat > "$SEC_PROJ2/resources/response.yaml" <<'YAML'
actionId: response
name: Response
apiResponse:
  success: true
  response:
    shared: "{{ secret('shared') }}"
    cfg: "{{ secret('cfg_key') }}"
YAML
cat > "$SEC_DIR/config.yaml" <<'YAML'
secrets:
  shared: from-config
  cfg_key: ${SEC_CFG_ENV}
YAML
OUT=$(cd "$SEC_PROJ2" && HOME="$SEC_HOME" USERPROFILE="$(to_native_path "$SEC_HOME")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$SEC_DIR/config.yaml")" KDEPS_VAULT_PASSWORD="" SEC_CFG_ENV="cfg-from-env" "$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
if output_grep '"shared": "from-config"' "$OUT" && output_grep '"cfg": "cfg-from-env"' "$OUT"; then
    test_passed "secret() reads secrets: in ~/.kdeps/config.yaml with no vault password"
else
    test_failed "secret() from config.yaml" "$OUT"
fi

# KDEPS_SECRET_<NAME> in the environment answers secret('NAME') first, with
# no vault or config.yaml: how a container or a shipped binary gets secrets.
OUT=$(cd "$SEC_PROJ2" && HOME="$SEC_DIR/empty-home" USERPROFILE="$(to_native_path "$SEC_DIR/empty-home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$SEC_DIR/none.yaml")" KDEPS_VAULT_PASSWORD="" \
    KDEPS_SECRET_SHARED="from-env" KDEPS_SECRET_CFG_KEY="cfg-env" "$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
if output_grep '"shared": "from-env"' "$OUT" && output_grep '"cfg": "cfg-env"' "$OUT"; then
    test_passed "secret() reads KDEPS_SECRET_<NAME> from the environment"
else
    test_failed "secret() from KDEPS_SECRET_<NAME>" "$OUT"
fi
OUT=$(cd "$SEC_PROJ2" && HOME="$SEC_DIR/empty-home" USERPROFILE="$(to_native_path "$SEC_DIR/empty-home")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$SEC_DIR/none.yaml")" KDEPS_VAULT_PASSWORD="" "$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
if output_grep_fixed "in the environment as KDEPS_SECRET_CFG_KEY" "$OUT"; then
    test_passed "a missing secret names its KDEPS_SECRET_<NAME> variable"
else
    test_failed "missing secret names the env variable" "$OUT"
fi

# The same config with SEC_CFG_ENV unset: cfg_key is left out with a warning
# and kdeps run stops before it starts (here at the locked machine vault, the
# next place that could hold it), instead of passing an empty secret.
OUT=$(cd "$SEC_PROJ2" && HOME="$SEC_HOME" USERPROFILE="$(to_native_path "$SEC_HOME")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$SEC_DIR/config.yaml")" KDEPS_VAULT_PASSWORD="" SEC_CFG_ENV="" "$KDEPS_BIN" run workflow.yaml </dev/null 2>&1)
if output_grep_fixed '${SEC_CFG_ENV} is not set in the environment' "$OUT" \
    && output_grep_fixed "secret('cfg_key')" "$OUT" && ! output_grep_fixed '"cfg":' "$OUT"; then
    test_passed "secret() from config.yaml with an unset \${VAR} stops kdeps run"
else
    test_failed "secret() from config.yaml with an unset \${VAR}" "$OUT"
fi

# kdeps secret list shows the names under secrets: in config.yaml (never the
# values) and the order secret('NAME') reads its places in.
OUT=$(cd "$SEC_PROJ2" && HOME="$SEC_HOME" USERPROFILE="$(to_native_path "$SEC_HOME")" \
    KDEPS_CONFIG_PATH="$(to_native_path "$SEC_DIR/config.yaml")" KDEPS_VAULT_PASSWORD="" SEC_CFG_ENV="x" "$KDEPS_BIN" secret list 2>&1)
if output_grep_fixed "(secrets:, plain text):" "$OUT" && output_grep_fixed "  shared" "$OUT" \
    && output_grep_fixed "secret('NAME') takes the first of:" "$OUT" && ! output_grep_fixed "from-config" "$OUT"; then
    test_passed "secret list shows config.yaml secret names and the lookup order"
else
    test_failed "secret list with config.yaml secrets" "$OUT"
fi

# A misspelled name is found before anything runs, with a did-you-mean:
# kdeps validate and kdeps run both fail on it. With no password, validate
# warns that it could not check the names, and run stops before it starts.
cp "$SEC_PROJ/resources/response.yaml" "$SEC_DIR/response.good"
sed "s/secret('db.pass')/secret('db.pas')/" "$SEC_DIR/response.good" > "$SEC_PROJ/resources/response.yaml"
OUT=$(sec validate workflow.yaml 2>&1)
OUT2=$(sec run workflow.yaml </dev/null 2>&1)
if output_grep_fixed "nothing holds secret('db.pas'); did you mean \"db.pass\"?" "$OUT" \
    && output_grep_fixed "kdeps secret set db.pas" "$OUT" \
    && output_grep_fixed "nothing holds secret('db.pas')" "$OUT2" && ! output_grep_fixed '"shared":' "$OUT2"; then
    test_passed "secret() with a misspelled name fails validate and run, with a did-you-mean"
else
    test_failed "secret() misspelled name" "$OUT $OUT2"
fi
OUT=$(SEC_PW="" sec validate workflow.yaml </dev/null 2>&1)
if output_grep_fixed "the vault is locked, so the names were not checked" "$OUT" && output_grep "Validation successful" "$OUT"; then
    test_passed "secret() with no password: validate warns that it did not check the names"
else
    test_failed "secret() validate locked" "$OUT"
fi
cp "$SEC_DIR/response.good" "$SEC_PROJ/resources/response.yaml"

OUT=$(SEC_PW="wrong" sec secret list 2>&1)
if output_grep "wrong password" "$OUT"; then
    test_passed "secret list with a wrong password fails"
else
    test_failed "secret list wrong password" "$OUT"
fi

OUT=$(sec secret remove shared 2>&1)
OUT2=$(sec run workflow.yaml 2>&1)
if output_grep "Removed shared" "$OUT" && output_grep '"shared": "from-global"' "$OUT2"; then
    test_passed "secret rm drops the project value; the global value is used"
else
    test_failed "secret rm" "$OUT $OUT2"
fi

OUT=$(sec secret set shared value-on-the-line 2>&1)
if grep -qF 'printf %s "$VALUE" | kdeps secret set shared' <<<"$OUT" && ! output_grep "value-on-the-line" "$OUT"; then
    test_passed "secret set NAME VALUE refuses the value and shows the prompt and stdin forms"
else
    test_failed "secret set NAME VALUE hint" "$OUT"
fi

rm -rf "$SEC_DIR"
echo ""
