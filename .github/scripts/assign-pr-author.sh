#!/usr/bin/env bash
# PR作成時に Assignee を決める。
#
# - 作成者がユーザーなら、そのアカウントを Assignee にする
# - dependabot などの bot は Assignee にしない
# - Cursor などの AI エージェントが bot として PR を作った場合は、
#   コミットの作者（Co-authored-by を含む）から実行した GitHub アカウントを Assignee にする

set -euo pipefail

# [bot] サフィックスを持たない、エージェントやツールのアカウント。
# Copilot は type が Bot だが login が Copilot のままになる。
# cursoragent は User だが、実行者ではなくコミット作者として付く。
TOOL_LOGINS="cursoragent copilot"

# bot の login から [bot] を除いた名前。ここにあるときだけコミットから実行者を探す。
AI_AGENT_NAMES="cursor cursoragent copilot copilot-swe-agent claude claude-code-action anthropic-claude devin devin-ai-integration"

is_tool_login() {
  local login="${1,,}"
  local tool
  for tool in $TOOL_LOGINS; do
    if [[ "$login" == "$tool" ]]; then
      return 0
    fi
  done
  return 1
}

is_bot_login() {
  local login="${1,,}"
  [[ "$login" =~ \[bot\]$ ]]
}

is_assignable_login() {
  local login="$1"
  [[ -n "$login" ]] || return 1
  if is_bot_login "$login" || is_tool_login "$login"; then
    return 1
  fi
  return 0
}

normalize_login() {
  local login="${1,,}"
  printf '%s\n' "${login%\[bot\]}"
}

is_ai_agent_name() {
  local name="$1"
  local agent
  for agent in $AI_AGENT_NAMES; do
    if [[ "$name" == "$agent" ]]; then
      return 0
    fi
  done
  return 1
}

# 作成者自身が AI エージェントのときだけ、コミットから実行者を探す。
# login が cursor の人間は対象にしない。
is_ai_agent_author() {
  local login="$1"
  local type="$2"
  local normalized
  normalized="$(normalize_login "$login")"
  is_ai_agent_name "$normalized" || return 1

  if [[ "$type" == "Bot" ]] || is_bot_login "$login" || is_tool_login "$login"; then
    return 0
  fi
  return 1
}

is_tool_email() {
  local email="${1,,}"
  [[ -n "$email" ]] || return 1
  [[ "$email" == "cursoragent@cursor.com" ]] && return 0
  [[ "$email" == *@anthropic.com ]] && return 0
  [[ "$email" == *@aider.chat ]] && return 0
  [[ "$email" == "noreply@github.com" ]] && return 0
  [[ "$email" =~ \[bot\]@ ]] && return 0
  return 1
}

login_from_noreply_email() {
  local email="$1"
  local lower="${email,,}"
  [[ "$lower" == *@users.noreply.github.com ]] || return 0

  local localpart="${email%%@*}"
  if [[ "$localpart" =~ ^[0-9]+\+(.+)$ ]]; then
    printf '%s\n' "${BASH_REMATCH[1]}"
    return 0
  fi
  printf '%s\n' "$localpart"
}

# 第1引数はメール、第2引数は GitHub が解決した login。解決できなければ何も出さない。
resolve_author_login() {
  local email="$1"
  local login="$2"
  if [[ -n "$email" ]] && is_tool_email "$email"; then
    return 0
  fi
  if [[ -n "$login" ]]; then
    printf '%s\n' "$login"
    return 0
  fi
  if [[ -n "$email" ]]; then
    login_from_noreply_email "$email"
  fi
}

author_needs_commit_lookup() {
  local login="$1"
  local type="$2"
  if [[ "$type" != "Bot" ]] && is_assignable_login "$login"; then
    return 1
  fi
  is_ai_agent_author "$login" "$type"
}

# 標準入力は「email<TAB>login」の行。Assignee にする login を1つ出す。
choose_assignee() {
  local author_login="$1"
  local author_type="$2"

  if [[ "$author_type" != "Bot" ]] && is_assignable_login "$author_login"; then
    printf '%s\n' "$author_login"
    return 0
  fi
  if ! is_ai_agent_author "$author_login" "$author_type"; then
    return 0
  fi

  local email login resolved
  while IFS=$'\t' read -r email login; do
    [[ -z "$email" && -z "$login" ]] && continue
    resolved="$(resolve_author_login "$email" "$login")"
    if [[ -n "$resolved" ]] && is_assignable_login "$resolved"; then
      printf '%s\n' "$resolved"
      return 0
    fi
  done
}

commits_json_to_tsv() {
  jq -r '
    .data.repository.pullRequest.commits.nodes[]?.commit.authors.nodes[]?
    | [(.email // ""), (.user.login // "")]
    | @tsv
  '
}

fetch_commit_author_tsv() {
  local owner="${REPO%%/*}"
  local name="${REPO#*/}"
  local query
  query=$(cat <<'EOF'
query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      commits(first: 100) {
        nodes {
          commit {
            authors(first: 20) {
              nodes {
                email
                user { login }
              }
            }
          }
        }
      }
    }
  }
}
EOF
)

  local response
  response="$(gh api graphql -f query="$query" -f owner="$owner" -f name="$name" -F number="$PR_NUMBER")"
  if jq -e 'has("errors")' >/dev/null <<<"$response"; then
    echo "コミット作者の取得に失敗しました" >&2
    jq '.errors' <<<"$response" >&2
    return 1
  fi
  if ! jq -e '.data.repository.pullRequest != null' >/dev/null <<<"$response"; then
    echo "PRの取得に失敗しました" >&2
    return 1
  fi
  commits_json_to_tsv <<<"$response"
}

assign_issue() {
  local assignee="$1"
  jq -n --arg login "$assignee" '{assignees: [$login]}' \
    | gh api --method POST \
      -H "Accept: application/vnd.github+json" \
      "repos/${REPO}/issues/${PR_NUMBER}/assignees" \
      --input - \
      --jq '.assignees[].login'
}

main() {
  : "${REPO:?REPO is required}"
  : "${PR_NUMBER:?PR_NUMBER is required}"
  : "${AUTHOR_LOGIN:?AUTHOR_LOGIN is required}"
  : "${AUTHOR_TYPE:?AUTHOR_TYPE is required}"
  : "${GH_TOKEN:?GH_TOKEN is required}"

  local tsv=""
  if author_needs_commit_lookup "$AUTHOR_LOGIN" "$AUTHOR_TYPE"; then
    tsv="$(fetch_commit_author_tsv)"
  fi

  local assignee
  assignee="$(choose_assignee "$AUTHOR_LOGIN" "$AUTHOR_TYPE" <<<"$tsv")"
  if [[ -z "$assignee" ]]; then
    echo "Assigneeは設定しません (author=${AUTHOR_LOGIN}, type=${AUTHOR_TYPE})"
    return 0
  fi

  echo "Assigneeに ${assignee} を設定します"
  assign_issue "$assignee"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  main "$@"
fi
