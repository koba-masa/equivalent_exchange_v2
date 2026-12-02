#!/usr/bin/env bash
# assign-pr-author.sh の判定を、GitHub へリクエストせずに確認する。
# gh のモックは main から間接的に呼ばれる。
# shellcheck disable=SC2317

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source-path=SCRIPTDIR
# shellcheck source=assign-pr-author.sh
source "$SCRIPT_DIR/assign-pr-author.sh"

failures=0

assert_eq() {
  local name="$1"
  local expected="$2"
  local actual="$3"
  if [[ "$expected" != "$actual" ]]; then
    echo "FAIL: $name"
    echo "  expected: [${expected}]"
    echo "  actual:   [${actual}]"
    failures=$((failures + 1))
  else
    echo "PASS: $name"
  fi
}

assert_status() {
  local name="$1"
  local expected="$2"
  shift 2
  local actual=0
  "$@" || actual=$?
  if [[ "$expected" != "$actual" ]]; then
    echo "FAIL: $name"
    echo "  expected status: ${expected}"
    echo "  actual status:   ${actual}"
    failures=$((failures + 1))
  else
    echo "PASS: $name"
  fi
}

choose() {
  local author_login="$1"
  local author_type="$2"
  local tsv="$3"
  choose_assignee "$author_login" "$author_type" <<<"$tsv"
}

assert_status "koba-masa は Assignee にできる" 0 is_assignable_login "koba-masa"
assert_status "cursor[bot] は Assignee にしない" 1 is_assignable_login "cursor[bot]"
assert_status "dependabot[bot] は Assignee にしない" 1 is_assignable_login "dependabot[bot]"
assert_status "cursoragent は Assignee にしない" 1 is_assignable_login "cursoragent"
assert_status "Copilot は Assignee にしない" 1 is_assignable_login "Copilot"
assert_status "COPILOT は Assignee にしない" 1 is_assignable_login "COPILOT"
assert_status "login が claude のユーザーは Assignee にできる" 0 is_assignable_login "claude"
assert_status "空の login は Assignee にしない" 1 is_assignable_login ""

assert_status "cursor[bot] は AI エージェント" 0 is_ai_agent_author "cursor[bot]" "Bot"
assert_status "login が cursor のユーザーは AI エージェントではない" 1 is_ai_agent_author "cursor" "User"
assert_status "cursoragent は AI エージェント" 0 is_ai_agent_author "cursoragent" "User"
assert_status "dependabot は AI エージェントではない" 1 is_ai_agent_author "dependabot[bot]" "Bot"
assert_status "koba-masa は AI エージェントではない" 1 is_ai_agent_author "koba-masa" "User"
assert_status "copilot-swe-agent は AI エージェント" 0 is_ai_agent_author "copilot-swe-agent[bot]" "Bot"
assert_status "claude[bot] は AI エージェント" 0 is_ai_agent_author "claude[bot]" "Bot"
assert_status "login が claude のユーザーは AI エージェントではない" 1 is_ai_agent_author "claude" "User"
assert_status "Devin は AI エージェント" 0 is_ai_agent_author "devin-ai-integration[bot]" "Bot"
assert_status "Copilot 自体は AI エージェント" 0 is_ai_agent_author "Copilot" "Bot"

assert_status "Cursor Agent のメールはツール" 0 is_tool_email "cursoragent@cursor.com"
assert_status "Anthropic のメールはツール" 0 is_tool_email "noreply@anthropic.com"
assert_status "bot の noreply はツール" 0 is_tool_email "49699333+dependabot[bot]@users.noreply.github.com"
assert_status "ユーザーの noreply はツールではない" 1 is_tool_email "koba-masa@users.noreply.github.com"
assert_status "通常のメールはツールではない" 1 is_tool_email "rahul@gmail.com"

assert_eq "noreply から login を取る" "koba-masa" "$(login_from_noreply_email "koba-masa@users.noreply.github.com")"
assert_eq "id 付き noreply から login を取る" "koba-masa" "$(login_from_noreply_email "37115710+koba-masa@users.noreply.github.com")"
assert_eq "Copilot の noreply から login を取る" "Copilot" "$(login_from_noreply_email "198982749+Copilot@users.noreply.github.com")"
assert_eq "GitHub 以外のメールからは login を取らない" "" "$(login_from_noreply_email "rahul@gmail.com")"

assert_eq "ツールメールは login があっても捨てる" "" "$(resolve_author_login "cursoragent@cursor.com" "cursoragent")"
assert_eq "Anthropic のメールに紐づく login は捨てる" "" "$(resolve_author_login "noreply@anthropic.com" "claude")"
assert_eq "解決済みの login を使う" "brshood" "$(resolve_author_login "brshood@users.noreply.github.com" "brshood")"
assert_eq "login が空なら noreply から取る" "koba-masa" "$(resolve_author_login "koba-masa@users.noreply.github.com" "")"

assert_eq "ユーザーが作った PR はその人を Assignee にする" \
  "koba-masa" \
  "$(choose "koba-masa" "User" $'cursoragent@cursor.com\tcursoragent')"

assert_eq "login が cursor のユーザーは本人を Assignee にする" \
  "cursor" \
  "$(choose "cursor" "User" "")"

assert_eq "Cursor の bot PR は実行者を Assignee にする" \
  "koba-masa" \
  "$(choose "cursor[bot]" "Bot" $'cursoragent@cursor.com\tcursoragent\nkoba-masa@users.noreply.github.com\tkoba-masa')"

assert_eq "実行者が解決されていない Cursor PR は noreply から取る" \
  "koba-masa" \
  "$(choose "cursor[bot]" "Bot" $'cursoragent@cursor.com\t\n37115710+koba-masa@users.noreply.github.com\t')"

assert_eq "実行者がいない Cursor PR は Assignee にしない" \
  "" \
  "$(choose "cursor[bot]" "Bot" $'cursoragent@cursor.com\tcursoragent')"

assert_eq "dependabot は Assignee にしない" \
  "" \
  "$(choose "dependabot[bot]" "Bot" $'49699333+dependabot[bot]@users.noreply.github.com\tdependabot[bot]')"

assert_eq "Copilot の PR は依頼した人を Assignee にする" \
  "dtmland" \
  "$(choose "copilot-swe-agent[bot]" "Bot" $'4187045+dtmland@users.noreply.github.com\tdtmland\n198982749+Copilot@users.noreply.github.com\tCopilot')"

assert_eq "Devin の PR は依頼した人を Assignee にする" \
  "rahulerattu" \
  "$(choose "devin-ai-integration[bot]" "Bot" $'158243242+devin-ai-integration[bot]@users.noreply.github.com\tdevin-ai-integration[bot]\nrahulebiitr@gmail.com\trahulerattu')"

assert_eq "実行者が残っていない Claude の PR は Assignee にしない" \
  "" \
  "$(choose "claude[bot]" "Bot" $'41898282+claude[bot]@users.noreply.github.com\tgithub-actions[bot]\nnoreply@anthropic.com\tclaude')"

assert_eq "実行者が複数いるときは最初の人を Assignee にする" \
  "alice" \
  "$(choose "cursor[bot]" "Bot" $'alice@example.com\talice\nbob@example.com\tbob')"

fixture="$(cat <<'EOF'
{
  "data": {
    "repository": {
      "pullRequest": {
        "commits": {
          "nodes": [
            {
              "commit": {
                "authors": {
                  "nodes": [
                    {"email": "cursoragent@cursor.com", "user": {"login": "cursoragent"}},
                    {"email": "koba-masa@users.noreply.github.com", "user": {"login": "koba-masa"}}
                  ]
                }
              }
            }
          ]
        }
      }
    }
  }
}
EOF
)"
assert_eq "GraphQL の作者一覧から実行者を取る" \
  "koba-masa" \
  "$(choose "cursor[bot]" "Bot" "$(commits_json_to_tsv <<<"$fixture")")"

test_main_assigns_human() {
  local log
  log="$(mktemp)"
  gh() {
    if [[ "$1" == "api" && "$2" == "--method" ]]; then
      cat >"$log"
      echo "koba-masa"
      return 0
    fi
    echo "想定外の gh 呼び出し: $*" >&2
    return 1
  }
  export REPO="koba-masa/equivalent_exchange_v2"
  export PR_NUMBER="9"
  export AUTHOR_LOGIN="koba-masa"
  export AUTHOR_TYPE="User"
  export GH_TOKEN="fake"
  main >/dev/null
  assert_eq "ユーザーの PR は API で Assignee を設定する" \
    '{"assignees":["koba-masa"]}' \
    "$(jq -c . "$log")"
  unset -f gh
  rm -f "$log"
}

test_main_assigns_cursor_user() {
  local log
  log="$(mktemp)"
  gh() {
    if [[ "$1" == "api" && "$2" == "graphql" ]]; then
      if [[ "$*" != *"-F number="* ]]; then
        echo "PR 番号は Int として渡す必要があります: $*" >&2
        return 1
      fi
      cat <<'EOF'
{"data":{"repository":{"pullRequest":{"commits":{"nodes":[{"commit":{"authors":{"nodes":[{"email":"cursoragent@cursor.com","user":{"login":"cursoragent"}},{"email":"koba-masa@users.noreply.github.com","user":{"login":"koba-masa"}}]}}}]}}}}}
EOF
      return 0
    fi
    if [[ "$1" == "api" && "$2" == "--method" ]]; then
      cat >"$log"
      echo "koba-masa"
      return 0
    fi
    echo "想定外の gh 呼び出し: $*" >&2
    return 1
  }
  export REPO="koba-masa/equivalent_exchange_v2"
  export PR_NUMBER="9"
  export AUTHOR_LOGIN="cursor[bot]"
  export AUTHOR_TYPE="Bot"
  export GH_TOKEN="fake"
  main >/dev/null
  assert_eq "Cursor の bot PR は実行者を API で設定する" \
    '{"assignees":["koba-masa"]}' \
    "$(jq -c . "$log")"
  unset -f gh
  rm -f "$log"
}

test_main_skips_dependabot() {
  gh() {
    echo "bot の PR では API を呼ばない: $*" >&2
    return 1
  }
  export REPO="koba-masa/equivalent_exchange_v2"
  export PR_NUMBER="9"
  export AUTHOR_LOGIN="dependabot[bot]"
  export AUTHOR_TYPE="Bot"
  export GH_TOKEN="fake"
  local output
  output="$(main)"
  assert_eq "dependabot では設定しないとログに出す" \
    "Assigneeは設定しません (author=dependabot[bot], type=Bot)" \
    "$output"
  unset -f gh
}

test_main_assigns_human
test_main_assigns_cursor_user
test_main_skips_dependabot

if [[ "$failures" -ne 0 ]]; then
  echo "${failures} 件失敗しました"
  exit 1
fi
echo "すべて成功しました"
