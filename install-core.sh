#!/usr/bin/env bash
set -euo pipefail
umask 077

die() { printf '错误：%s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'HELP'
Rx-ui 无面板安装

  bash install-core.sh --control https://panel.example.com [选项]

  --control URL             RXControl 域名或完整登记地址
  --authorization TOKEN     登记令牌，可带 Bearer 前缀，也可用 RXCONTROL_TOKEN
  --protocol TYPE          hysteria2（默认）、vless（原生 TCP + REALITY + Vision）、anytls、tuic
  --start MODE             auto（默认）、systemd、openrc、background
  --host HOST              客户端访问的公网域名或 IP，省略时尝试识别公网 IP
  --port PORT              本机监听端口，首次留空随机选择 20001–65535
  --public-port PORT       转发后的公网端口，默认与监听端口相同
  --sni NAME               可留空。自签 Hysteria2 用 tls，VLESS 用 www.microsoft.com，证书模式按证书选择
  --cert FILE --key FILE    指定已有证书和私钥，TUIC 和 AnyTLS 使用此方式
  --name NAME              分享链接名称，默认使用主机名和协议名
  --node-id ID             登记编号，默认生成并保留
  --tag TAG                上报标签，可重复使用
  --chain-id ID            链式代理组编号（需与 --chain-role 配合使用）
  --chain-role ROLE        链式代理角色：relay（中间节点）或 exit（落地节点）
  --no-chain               取消已保存的链式代理角色，恢复普通单节点模式
  --report-only            重新上报已运行的节点
  --non-interactive        使用参数和默认值，关闭安装问答
  --help                   显示帮助
HELP
}

control=${RXCONTROL_URL:-}
authorization=${RXCONTROL_TOKEN:-}
unset RXCONTROL_TOKEN
protocol= backend= host= port= public_port= sni= cert_input= key_input= name= node_id=
chain_id= chain_role=
no_chain=0
report_only=0
sni_supplied=0
interactive=0
[[ ! -t 0 ]] || interactive=1
tags=()
forbidden='[[:cntrl:]]'

while (( $# )); do
  case "$1" in
    --help|-h) usage; exit 0 ;;
    --report-only) report_only=1; shift; continue ;;
    --no-chain) no_chain=1; shift; continue ;;
    --non-interactive) interactive=0; shift; continue ;;
    --control|--authorization|--protocol|--start|--host|--port|--public-port|--sni|--cert|--key|--name|--node-id|--tag|--chain-id|--chain-role)
      [[ $# -ge 2 && ( -n "$2" || "$1" == --sni ) ]] || die "$1 缺少参数值"
      case "$1" in
        --control) control=$2 ;;
        --authorization) authorization=$2 ;;
        --protocol) protocol=$2 ;;
        --start) backend=$2 ;;
        --host) host=$2 ;;
        --port) port=$2 ;;
        --public-port) public_port=$2 ;;
        --sni) sni=$2; sni_supplied=1 ;;
        --cert) cert_input=$2 ;;
        --key) key_input=$2 ;;
        --name) name=$2 ;;
        --node-id) node_id=$2 ;;
        --tag) tags+=("$2") ;;
        --chain-id) chain_id=$2 ;;
        --chain-role) chain_role=$2 ;;
      esac
      shift 2 ;;
    *) die "未知选项 $1，可用 --help 查看参数" ;;
  esac
done

prompt() {
  local question=$1 fallback=$2 value=
  if (( interactive )); then
    printf '%s [%s]：' "$question" "$fallback" >&2
    IFS= read -r value || true
  fi
  printf '%s\n' "${value:-$fallback}"
}

install_dependencies() {
  local missing=() tool
  for tool in "$@"; do
    if ! command -v "$tool" >/dev/null 2>&1; then missing+=("$tool"); fi
  done
  (( ${#missing[@]} > 0 )) || return 0
  if command -v apk >/dev/null 2>&1; then
    apk add --no-cache ca-certificates "${missing[@]}"
  elif command -v apt-get >/dev/null 2>&1; then
    apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates "${missing[@]}"
  elif command -v dnf >/dev/null 2>&1; then
    dnf install -y ca-certificates "${missing[@]}"
  elif command -v yum >/dev/null 2>&1; then
    yum install -y ca-certificates "${missing[@]}"
  else
    die "请先安装依赖 ${missing[*]}"
  fi
}

read_port() {
  local value=$1
  [[ "$value" =~ ^[0-9]{1,5}$ ]] && (( 10#$value >= 1 && 10#$value <= 65535 )) || die "端口须为 1–65535"
  printf '%d\n' "$((10#$value))"
}

protocol_network() {
  case "$protocol" in hysteria2|tuic) printf 'udp' ;; *) printf 'tcp' ;; esac
}

pick_port() {
  local network table occupied candidate hex attempt
  local -a tables=()
  network=$(protocol_network)
  for table in "/proc/net/$network" "/proc/net/${network}6"; do
    if [[ -r "$table" ]]; then tables+=("$table"); fi
  done
  (( ${#tables[@]} )) || die '无法读取本机端口状态，请使用 --port 指定监听端口'
  occupied=$(awk 'FNR > 1 {split($2, address, ":"); print toupper(address[2])}' "${tables[@]}") || die '无法读取本机端口状态'
  occupied=$'\n'"$occupied"$'\n'
  for ((attempt=0; attempt<100; attempt++)); do
    candidate=$((20001 + ((RANDOM << 15 | RANDOM) % 45535)))
    printf -v hex '%04X' "$candidate"
    if [[ "$occupied" != *$'\n'"$hex"$'\n'* ]]; then
      printf '%s\n' "$candidate"
      return
    fi
  done
  die '未找到可用高端口，请使用 --port 指定监听端口'
}

host_value() {
  local value=$1
  if [[ "$value" == \[*\] ]]; then value=${value:1:${#value}-2}; fi
  if [[ "$value" == *:* ]]; then
    [[ ${#value} -le 45 && "$value" =~ ^[0-9a-fA-F.:]+$ && "$value" != *:::* ]] || die "${2}须为有效的 IPv6 地址"
  else
    [[ ${#value} -le 253 && "$value" =~ ^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$ ]] || die "${2}须为域名或 IP 地址"
  fi
  printf '%s\n' "$value"
}

control_endpoint() {
  local value=${1%/}
  local authority='(\[[a-fA-F0-9:]+\]|[a-zA-Z0-9.-]+)(:[0-9]{1,5})?'
  local loopback='(localhost|127\.0\.0\.1|\[::1\])(:[0-9]{1,5})?'
  if [[ "$value" =~ ^https://$authority(/api/nodes/register)?$ || "$value" =~ ^http://$loopback(/api/nodes/register)?$ ]]; then
    if [[ "$value" != */api/nodes/register ]]; then value+=/api/nodes/register; fi
    printf '%s\n' "$value"
  else
    die '请通过 --control 提供 RXControl 的 HTTPS 域名或登记地址，本机可用 HTTP'
  fi
}

download_public_ip() {
  curl -q -4 -fsS --connect-timeout 3 --max-time 5 --proto '=https' https://api.ipify.org ||
    curl -q -6 -fsS --connect-timeout 3 --max-time 5 --proto '=https' https://api6.ipify.org
}

ensure_core() {
  [[ ! -x "$core_bin" ]] || return 0
  local version=1.14.7 arch checksum release_dir
  if [[ -n "${RXUI_SING_BOX_BIN:-}" ]]; then
    [[ -x "$RXUI_SING_BOX_BIN" ]] || die 'RXUI_SING_BOX_BIN 须指向可执行的 sing-box'
    install -m 0755 "$RXUI_SING_BOX_BIN" "$scratch/sing-box"
    mv -f -- "$scratch/sing-box" "$core_bin"
    return
  fi
  case "$(uname -m)" in
    x86_64|amd64)
      if [[ -e /lib/ld-musl-x86_64.so.1 ]]; then
        arch=amd64-musl; checksum=eeefe94753321ecf679d5f12e5e7c287889304be50a7185b975a55a6e900fc39
      else
        arch=amd64; checksum=f75e976ec0159c7d4734708d66247303a3f5c923614aa37c5764bfd82e57b97a
      fi ;;
    aarch64|arm64)
      if [[ -e /lib/ld-musl-aarch64.so.1 ]]; then
        arch=arm64-musl; checksum=bac1ea2997b5483704d851bc734a88bad97843c026f3458b6440b064ecc2594f
      else
        arch=arm64; checksum=281d1ac13395622b14c79db146403fdae6d16b1eb7ac421dfbc29e55a6e0d54a
      fi ;;
    *) die '当前架构请通过 RXUI_SING_BOX_BIN 指定已安装的 sing-box' ;;
  esac
  release_dir="sing-box-$version-linux-$arch"
  printf '下载 sing-box %s (%s)…\n' "$version" "$arch"
  curl -q -fsSL --proto '=https' --proto-redir '=https' --retry 2 --connect-timeout 10 --max-time 120 \
    -o "$scratch/core.tar.gz" "https://github.com/SagerNet/sing-box/releases/download/v$version/$release_dir.tar.gz"
  printf '%s  %s\n' "$checksum" "$scratch/core.tar.gz" | sha256sum -c - >/dev/null || die 'sing-box 发布包 SHA-256 校验失败'
  tar -xOzf "$scratch/core.tar.gz" "$release_dir/sing-box" > "$scratch/sing-box"
  chmod 0755 "$scratch/sing-box"
  mv -f -- "$scratch/sing-box" "$core_bin"
  rm -f -- "$scratch/core.tar.gz"
}

normalize_chain_options() {
  if (( no_chain )); then
    [[ -z "$chain_id" && -z "$chain_role" ]] || die '--no-chain 不能与 --chain-id 或 --chain-role 同时使用'
    chain_id=
    chain_role=
    return 0
  fi
  if [[ -z "$chain_id" && -z "$chain_role" ]]; then
    chain_id=$(read_state chainId)
    chain_role=$(read_state chainRole)
  fi
  if [[ -z "$chain_id" && -z "$chain_role" ]]; then
    return 0
  fi
  [[ -n "$chain_id" && -n "$chain_role" ]] || die '链式代理需同时提供 --chain-id 与 --chain-role'
  [[ "$chain_id" =~ ^[A-Za-z0-9_-]{8,64}$ ]] || die '--chain-id 须为 8–64 位字母、数字、下划线或连字符'
  case "${chain_role,,}" in
    relay|entry|middle) chain_role=relay ;;
    exit|landing) chain_role=exit ;;
    *) die '--chain-role 须为 relay（中间节点）或 exit（落地节点）' ;;
  esac
}

chain_sync_endpoint() {
  local reply_url=$1 base
  if [[ "$reply_url" =~ ^https?:// ]]; then
    printf '%s\n' "$reply_url"
    return 0
  fi
  base=${control%/api/nodes/register}
  if [[ -n "$reply_url" && "$reply_url" == /* ]]; then
    printf '%s%s\n' "$base" "$reply_url"
  else
    printf '%s/api/nodes/chain-sync\n' "$base"
  fi
}

build_core_config() {
  local inbound_file=$1 dest_file=$2 outbound_file=${3:-}
  if [[ "$chain_role" == relay ]]; then
    if [[ -n "$outbound_file" && -s "$outbound_file" ]]; then
      jq --slurpfile outbound "$outbound_file" '{
        log: {level: "info"},
        inbounds: [.],
        outbounds: [$outbound[0], {type: "direct", tag: "direct"}],
        dns: {servers: [{type: "local", tag: "system"}]},
        route: {
          final: "chain-exit",
          default_domain_resolver: "system",
          rules: [{ip_is_private: true, action: "reject"}]
        }
      }' "$inbound_file" > "$dest_file" || die '生成链式中间节点配置失败'
    else
      jq '{
        log: {level: "info"},
        inbounds: [.],
        outbounds: [{type: "direct", tag: "direct"}],
        dns: {servers: [{type: "local", tag: "system"}]},
        route: {final: "direct", rules: [{inbound: [.tag], action: "reject"}]}
      }' "$inbound_file" > "$dest_file" || die '生成链式待配对配置失败'
    fi
  else
    jq '{
      log: {level: "info"},
      inbounds: [.],
      outbounds: [{type: "direct", tag: "direct"}],
      dns: {servers: [{type: "local", tag: "system"}]},
      route: {final: "direct", rules: [{action: "resolve", server: "system"}, {ip_is_private: true, action: "reject"}]}
    }' "$inbound_file" > "$dest_file" || die '生成 sing-box 配置失败'
  fi
  chmod 0600 "$dest_file"
}

apply_relay_chain_response() {
  local active_dir sync_token reply_sync_url sync_url paired revision peer_name
  active_dir=$(readlink -f "$root/current") || die '无法读取当前运行目录'
  sync_token=$(jq -er '.chain.syncToken // empty' "$scratch/response" 2>/dev/null || true)
  reply_sync_url=$(jq -r '.chain.syncUrl // empty' "$scratch/response" 2>/dev/null || true)
  paired=$(jq -r 'if .chain.paired == true then "true" else "false" end' "$scratch/response" 2>/dev/null || printf 'false')
  revision=$(jq -r '.chain.revision // "unpaired"' "$scratch/response" 2>/dev/null || printf 'unpaired')
  peer_name=$(jq -r '.chain.peerName // empty' "$scratch/response" 2>/dev/null || true)

  if [[ "$paired" == true ]] && jq -e '.chain.outbound | select(type == "object" and .tag == "chain-exit")' "$scratch/response" > "$scratch/chain-outbound.json" 2>/dev/null; then
    build_core_config "$active_dir/inbound.json" "$scratch/paired-config.json" "$scratch/chain-outbound.json"
    if GOMEMLIMIT="$RXUI_CORE_GOMEMLIMIT" "$core_bin" check -c "$scratch/paired-config.json"; then
      cp -f -- "$scratch/chain-outbound.json" "$active_dir/chain-outbound.json"
      chmod 0600 "$active_dir/chain-outbound.json"
      mv -f -- "$scratch/paired-config.json" "$active_dir/config.json"
      if stop_backend && start_backend && verify_backend; then
        printf '链式代理已配对生效：流量将经由落地节点%s转发。\n' "${peer_name:+（$peer_name）}"
      else
        die '链式代理配对配置应用后内核重启失败，请检查服务日志'
      fi
    else
      printf '警告：落地节点出站配置校验未通过，保持待配对保护状态。\n' >&2
      revision=unpaired
    fi
  else
    revision=unpaired
    printf '链式代理中间节点已登记：正在后台等待落地节点上线并自动完成配对。\n'
  fi

  if [[ "$sync_token" =~ ^[A-Za-z0-9_-]{43}$ ]]; then
    sync_url=$(chain_sync_endpoint "$reply_sync_url")
    (umask 077; jq -n --arg syncUrl "$sync_url" --arg syncToken "$sync_token" \
      --arg chainId "$chain_id" --arg nodeId "$node_id" --arg revision "$revision" \
      '{$syncUrl,$syncToken,$chainId,$nodeId,$revision}' > "$scratch/chain-sync.json")
    mv -f -- "$scratch/chain-sync.json" "$active_dir/chain-sync.json"
    write_chain_sync_runner
    stop_chain_sync || true
    install_chain_sync && start_chain_sync || printf '警告：无法启动链式代理后台同步守护进程，落地节点变更后请以 --report-only 重新同步。\n' >&2
  fi
}

report_node() {
  local payload=$1 http_code id paired peer_name
  printf 'Authorization: Bearer %s\nContent-Type: application/json\n' "$authorization" > "$scratch/headers"
  if ! http_code=$(curl -q -sS --connect-timeout 8 --max-time 15 --retry 2 --retry-max-time 30 \
      --header "@$scratch/headers" --data-binary "@$payload" --output "$scratch/response" \
      --write-out '%{http_code}' --url "$control"); then
    die '节点已在本机运行，上报连接失败。可排查后以 --report-only 重试'
  fi
  case "$http_code" in
    200|201)
      id=$(jq -er '.id | select(type == "number")' "$scratch/response") || die '上报响应无节点编号，请检查 RXControl 后重试'
      if [[ "$chain_role" == relay ]]; then
        printf 'RXControl 上报成功（链式代理 · 中间节点），登记编号 %s，管理后台节点 #%s\n' "$node_id" "$id"
        apply_relay_chain_response
      elif [[ "$chain_role" == exit ]]; then
        paired=$(jq -r 'if .chain.paired == true then "true" else "false" end' "$scratch/response" 2>/dev/null || printf 'false')
        peer_name=$(jq -r '.chain.peerName // empty' "$scratch/response" 2>/dev/null || true)
        if [[ "$paired" == true ]]; then
          printf 'RXControl 上报成功（链式代理 · 落地节点，已关联中间节点%s），登记编号 %s，管理后台节点 #%s\n' "${peer_name:+ $peer_name}" "$node_id" "$id"
        else
          printf 'RXControl 上报成功（链式代理 · 落地节点，等待中间节点接入），登记编号 %s，管理后台节点 #%s\n' "$node_id" "$id"
        fi
      else
        printf 'RXControl 上报成功，登记编号 %s，管理后台节点 #%s\n' "$node_id" "$id"
      fi ;;
    401|403) die '节点已在本机运行，登记令牌未获授权。更新令牌后以 --report-only 重试' ;;
    *) die "节点已在本机运行，上报返回 HTTP $http_code。修正设置后以 --report-only 重试" ;;
  esac
}

read_state() {
  [[ -n "$previous" ]] || return 0
  jq -er --arg key "$1" '.[$key] // empty' "$previous/node.json"
}

drop_generation() {
  [[ "$1" == "$root/".node-* && -d "$1" && ! -L "$1" ]] || return 0
  rm -rf -- "$1"
}

activate_generation() {
  ln -s -- "${1##*/}" "$scratch/current" && mv -fT -- "$scratch/current" "$root/current"
}

clean_install() {
  if [[ -n "$work" && "$(readlink -f "$root/current" 2>/dev/null || true)" != "$work" ]]; then
    drop_generation "$work"
  fi
  rm -rf -- "$scratch"
}

write_registration() {
  local uri=$1 destination=$2 cert_source=${3:-} tag
  printf '%s' "$uri" > "$scratch/uri"
  local -a jq_args=(--arg nodeId "$node_id" --rawfile uri "$scratch/uri" --arg chainId "$chain_id" --arg chainRole "$chain_role")
  local jq_expr='{nodeId:$nodeId,uri:$uri}'
  if (( ${#tags[@]} )); then
    (( ${#tags[@]} <= 20 )) || die '最多填写 20 个上报标签'
    for tag in "${tags[@]}"; do
      [[ "$tag" =~ [^[:space:]] && ${#tag} -le 48 && ! "$tag" =~ $forbidden ]] || die '上报标签须为 1–48 个字符'
    done
    printf '%s\n' "${tags[@]}" | jq -Rsc 'split("\n")[:-1]' > "$scratch/tags.json"
    jq_args+=(--slurpfile tags "$scratch/tags.json")
    jq_expr+=' | .tags = $tags[0]'
  fi
  if [[ -n "$chain_id" && -n "$chain_role" ]]; then
    jq_expr+=' | .chainId = $chainId | .chainRole = $chainRole'
    if [[ "$chain_role" == exit && -n "$cert_source" && -f "$cert_source" ]] && protocol_is_self_signed "$cert_source"; then
      jq_args+=(--rawfile certPem "$cert_source")
      jq_expr+=' | .certPem = $certPem'
    fi
  fi
  jq -n "${jq_args[@]}" "$jq_expr" > "$destination"
}

install_node() {
  local previous_backend=$1 previous_running=0 selected_backend=$backend
  if [[ -n "$previous_backend" ]]; then
    backend=$previous_backend
    if backend_pid >/dev/null; then previous_running=1; fi
    stop_backend || die '无法停止当前独立内核，未切换配置'
  fi
  backend=$selected_backend
  if ! activate_generation "$work" || ! install_backend || ! start_backend || ! verify_backend; then
    printf '独立内核启动失败，正在恢复原配置。\n' >&2
    stop_backend || true
    if [[ "$backend" != "$previous_backend" ]]; then disable_backend || true; fi
    if [[ -n "$previous" ]]; then
      rm -f -- "$scratch/current"
      if ! activate_generation "$previous"; then die '启动失败，且无法恢复原配置链接'; fi
      backend=$previous_backend
      if (( previous_running )); then
        port=$(read_state port)
        protocol=$(read_state protocol)
        if ! install_backend || ! start_backend || ! verify_backend; then die '已恢复原配置，但原内核启动失败'; fi
      fi
    else
      rm -f -- "$root/current"
    fi
    die '独立内核启动失败，未上报节点。请检查端口和服务日志'
  fi
  if [[ -n "$previous_backend" && "$previous_backend" != "$backend" ]]; then
    backend=$previous_backend
    disable_backend || printf '无法关闭旧启动方式的开机项，请检查服务状态。\n' >&2
    backend=$selected_backend
  fi
  if [[ -n "$previous" ]]; then drop_generation "$previous"; fi
}

main() {
  [[ $EUID -eq 0 ]] || die '请使用 root 运行安装脚本'
  [[ "$(uname -s)" == Linux ]] || die '此安装脚本适用于 Linux'
  root=${RXUI_CORE_DIR:-/etc/rxui-core}
  root=${root%/}
  [[ "$root" =~ ^(/[a-zA-Z0-9_.-]+){2,}$ && "/$root/" != */../* && "/$root/" != */./* ]] || die '独立内核目录须为普通绝对路径'
  if [[ -e "$root" || -L "$root" ]]; then
    [[ -d "$root" && ! -L "$root" && -O "$root" ]] || die '独立内核目录须由 root 持有且不能是符号链接'
    if [[ ! -f "$root/.rxui-core" ]]; then
      (shopt -s nullglob dotglob; entries=("$root"/*); (( ${#entries[@]} == 0 ))) || die '独立内核目录已被其他文件占用'
    fi
  fi
  install -d -m 0700 -- "$root"
  root=$(cd -- "$root" && pwd -P)
  [[ "$root" =~ ^(/[a-zA-Z0-9_.-]+){2,}$ ]] || die '独立内核目录的实际路径含不支持的字符'
  [[ ! -L "$root/.rxui-core" ]] || die '独立内核标记文件不能是符号链接'
  : > "$root/.rxui-core"
  scratch="$root/.installer-lock"
  mkdir -m 0700 -- "$scratch" || die "另一个安装占用 $scratch"
  work=
  trap clean_install EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  previous=
  if [[ -e "$root/current" || -L "$root/current" ]]; then
    previous=$(readlink -f "$root/current") || die '无法读取原配置'
    [[ -L "$root/current" && "$previous" == "$root/".node-* && -f "$previous/node.json" ]] || die '无法确认原配置由此安装器管理'
  fi
  if (( report_only )); then
    [[ -n "$previous" ]] || die '请先安装并启动独立内核'
    install_dependencies curl jq
  else
    install_dependencies curl jq openssl
  fi
  RXUI_CORE_GOMEMLIMIT=${RXUI_CORE_GOMEMLIMIT:-32MiB}
  [[ "$RXUI_CORE_GOMEMLIMIT" =~ ^[1-9][0-9]*(MiB|GiB)$ || "$RXUI_CORE_GOMEMLIMIT" == off ]] || die 'RXUI_CORE_GOMEMLIMIT 须为 MiB、GiB 或 off，例如 32MiB'
  core_bin="$root/sing-box"
  active_config="$root/current/config.json"
  control=${control:-$(read_state control)}
  if [[ -z "$control" ]]; then control=$(prompt 'RXControl 地址' ''); fi
  control=$(control_endpoint "$control") || exit 1
  if [[ -z "$authorization" && "$interactive" == 1 ]]; then
    printf 'RXControl 登记令牌：' >&2
    IFS= read -rs authorization || true
    printf '\n' >&2
  fi
  if [[ "$authorization" =~ ^[Bb][Ee][Aa][Rr][Ee][Rr][[:space:]]+([A-Za-z0-9_-]{43})$ ]]; then
    authorization=${BASH_REMATCH[1]}
  fi
  [[ "$authorization" =~ ^[A-Za-z0-9_-]{43}$ ]] || die '请用 RXCONTROL_TOKEN 或 --authorization 提供登记令牌'

  local previous_backend previous_port previous_public_port previous_protocol previous_tls_mode previous_chain_role share_uri tls_mode
  previous_backend=$(read_state backend)
  previous_chain_role=$(read_state chainRole)
  if [[ -n "$previous" ]]; then
    case "$previous_backend" in systemd|openrc|background) ;; *) die '已保存的启动方式无效' ;; esac
  fi
  normalize_chain_options
  if (( report_only )); then
    backend=$previous_backend
    protocol=$(read_state protocol)
    port=$(read_state port)
    node_id=$(read_state nodeId)
    resolve_backend && verify_backend || die '独立内核未运行，未上报节点'
    share_uri=$(jq -er .uri "$previous/report.json")
    write_registration "$share_uri" "$scratch/report.json" "$previous/cert.pem"
    report_node "$scratch/report.json"
    cp -f -- "$scratch/report.json" "$previous/report.json"
    jq --arg control "$control" --arg chainId "$chain_id" --arg chainRole "$chain_role" \
      '.control = $control | .chainId = $chainId | .chainRole = $chainRole' "$previous/node.json" > "$scratch/node.json"
    mv -f -- "$scratch/node.json" "$previous/node.json"
    if [[ "$chain_role" != relay ]]; then
      stop_chain_sync || true
      disable_chain_sync || true
    fi
    return
  fi

  previous_protocol=$(read_state protocol)
  previous_tls_mode=$(read_state tlsMode)
  if [[ -z "$protocol" ]]; then
    protocol=$(prompt '节点协议（hysteria2 / vless / anytls / tuic）' "${previous_protocol:-hysteria2}")
  fi
  case "$protocol" in
    hy2|hysteria2) protocol=hysteria2 ;;
    vless|reality|vless-reality) protocol=vless ;;
    tuic|anytls) ;;
    *) die '此安装器支持 hysteria2、vless、anytls 和 tuic' ;;
  esac
  backend=${backend:-${previous_backend:-auto}}
  resolve_backend || exit 1
  host=${host:-$(read_state host)}
  if [[ -z "$host" ]]; then host=$(prompt '客户端访问的公网域名或 IP' "$(download_public_ip 2>/dev/null || true)"); fi
  [[ -n "$host" ]] || die '无法自动识别公网地址，请用 --host 指定客户端访问的域名或 IP'
  host=$(host_value "$host" '客户端地址') || exit 1
  previous_port=$(read_state port)
  previous_public_port=$(read_state publicPort)
  if [[ -z "$port" ]]; then
    local default_port=$previous_port
    if [[ -z "$default_port" ]]; then default_port=$(pick_port); fi
    port=$(prompt '本机监听端口' "$default_port")
  fi
  port=$(read_port "$port") || exit 1
  if [[ -z "$public_port" && -n "$previous_public_port" && "$previous_public_port" != "$previous_port" ]]; then
    public_port=$previous_public_port
  fi
  public_port=$(read_port "${public_port:-$port}") || exit 1
  configure_protocol_tls "$previous_protocol" "$previous_tls_mode"
  node_id=${node_id:-$(read_state nodeId)}
  node_id=${node_id:-rxui-$(openssl rand -hex 16)}
  if [[ -z "$name" && "$previous_chain_role" == "$chain_role" ]]; then
    name=$(read_state name)
  fi
  if [[ -z "$name" ]]; then
    case "$chain_role" in
      relay) name="$(hostname -s)-$protocol-链式入口" ;;
      exit) name="$(hostname -s)-$protocol-链式落地" ;;
      *) name="$(hostname -s)-$protocol" ;;
    esac
  fi
  [[ "$node_id" =~ [^[:space:]] && ${#node_id} -le 120 && ! "$node_id" =~ $forbidden ]] || die '登记编号须为 1–120 个有效字符'
  [[ "$name" =~ [^[:space:]] && ${#name} -le 120 && ! "$name" =~ $forbidden ]] || die '节点名称须为 1–120 个有效字符'

  listen=0.0.0.0
  if [[ "$host" == *:* ]] || grep -qs . /proc/net/if_inet6; then listen=::; fi
  work=$(mktemp -d "$root/.node-XXXXXX")
  prepare_protocol
  write_core_config
  write_registration "$share_uri" "$work/report.json" "$work/cert.pem"
  jq -n --arg control "$control" --arg nodeId "$node_id" --arg name "$name" --arg host "$host" --arg sni "$sni" \
    --arg protocol "$protocol" --arg backend "$backend" --arg port "$port" --arg publicPort "$public_port" \
    --arg tlsMode "$tls_mode" --arg chainId "$chain_id" --arg chainRole "$chain_role" \
    '{ $control,$nodeId,$name,$host,$sni,$protocol,$backend,$port,$publicPort,$tlsMode,$chainId,$chainRole }' > "$work/node.json"
  ensure_core
  GOMEMLIMIT="$RXUI_CORE_GOMEMLIMIT" "$core_bin" check -c "$work/config.json" || die 'sing-box 配置校验失败'
  if [[ "$chain_role" != relay ]]; then
    if [[ -n "$previous_backend" ]]; then
      local cur_backend=$backend
      backend=$previous_backend
      stop_chain_sync || true
      disable_chain_sync || true
      backend=$cur_backend
    fi
    stop_chain_sync || true
    disable_chain_sync || true
  fi
  install_node "$previous_backend"
  printf '独立内核已启动（%s，%s，本机端口 %s）。\n分享链接：%s\n' "$backend" "$protocol" "$port" "$share_uri"
  report_node "$work/report.json"
}

protocol_uri_encode() {
  printf '%s' "$1" | jq -sRr @uri
}

configure_protocol_tls() {
  local previous_protocol=$1 previous_tls_mode=$2 default_sni saved_sni= certificate=
  if [[ "$protocol" == vless ]]; then
    [[ -z "$cert_input" && -z "$key_input" ]] || die 'VLESS + REALITY 无需提供 --cert 或 --key'
    default_sni=www.microsoft.com
  else
    if [[ "$protocol" != hysteria2 && "$previous_tls_mode" != trusted ]]; then
      if [[ -z "$cert_input" ]]; then cert_input=$(prompt '受信任的 TLS 证书链文件' ''); fi
      if [[ -z "$key_input" ]]; then key_input=$(prompt 'TLS 私钥文件' ''); fi
      [[ -n "$cert_input" && -n "$key_input" ]] || die 'TUIC 和 AnyTLS 需提供 --cert 与 --key'
    fi
    certificate=$cert_input
    if [[ -z "$certificate" && "$previous_tls_mode" == trusted ]]; then certificate="$previous/cert.pem"; fi
    if [[ -n "$certificate" ]]; then
      default_sni=$(certificate_default_sni "$certificate")
    else
      default_sni=tls
    fi
  fi

  if (( sni_supplied )); then
    sni=${sni:-$default_sni}
  else
    if [[ "$protocol" == "$previous_protocol" && -z "$cert_input" ]]; then saved_sni=$(read_state sni); fi
    sni=$(prompt 'TLS SNI（可留空）' "${saved_sni:-$default_sni}")
  fi
  sni=$(host_value "$sni" 'TLS SNI') || exit 1
  if [[ "$protocol" == vless && ( "$sni" != *.* || "$sni" == *:* || "$sni" =~ ^[0-9]+(\.[0-9]+){3}$ ) ]]; then
    die 'VLESS + REALITY 的 SNI 须为可通过 TCP 443 访问、支持 TLS 1.3 的域名'
  fi
}

certificate_default_sni() {
  local certificate="$1" sni=$host cert_san san_marker alternative
  local -a verify_identity
  if [[ -r "$certificate" ]]; then
    protocol_certificate_options
    if protocol_has_san "$certificate" && openssl verify -partial_chain -trusted "$certificate" "${verify_identity[@]}" "$certificate" >/dev/null 2>&1; then
      printf '%s\n' "$host"
      return
    fi
    alternative=$(openssl x509 -in "$certificate" -noout -ext subjectAltName 2>/dev/null | awk -F ',' '
      {
        for (i=1; i<=NF; i++) {
          value=$i
          sub(/^[[:space:]]+/, "", value)
          if (dns == "" && value ~ /^DNS:[a-zA-Z0-9.-]+$/) dns=substr(value, 5)
          if (ip == "" && value ~ /^IP Address:[a-fA-F0-9:.]+$/) ip=substr(value, 12)
        }
      }
      END { print (dns != "" ? dns : ip) }
    ') || alternative=
  fi
  printf '%s\n' "${alternative:-$host}"
}

protocol_certificate_options() {
  verify_identity=()
  if [[ "$sni" == *:* || "$sni" =~ ^[0-9]+(\.[0-9]+){3}$ ]]; then
    [[ "$sni" =~ ^[a-fA-F0-9:.]+$ ]] || die 'TLS SNI 的 IP 地址格式无效。'
    cert_san="IP:$sni"
    verify_identity=(-verify_ip "$sni")
    san_marker='IP Address:'
  else
    [[ "$sni" =~ ^[a-zA-Z0-9]([a-zA-Z0-9.-]*[a-zA-Z0-9])?$ ]] || die 'TLS SNI 的域名格式无效。'
    cert_san="DNS:$sni"
    verify_identity=(-verify_hostname "$sni")
    san_marker='DNS:'
  fi
}

protocol_pair_matches() {
  local certificate="$1" key="$2" cert_pub key_pub
  [[ -f "$certificate" && -f "$key" ]] || return 1
  cert_pub=$(openssl x509 -in "$certificate" -noout -pubkey 2>/dev/null) || return 1
  key_pub=$(openssl pkey -in "$key" -passin pass: -pubout 2>/dev/null) || return 1
  [[ -n "$cert_pub" && "$cert_pub" == "$key_pub" ]]
}

protocol_has_san() {
  openssl x509 -in "$1" -noout -ext subjectAltName 2>/dev/null | grep -F "$san_marker" >/dev/null
}

protocol_verify_trusted() {
  protocol_has_san "$1" &&
    openssl verify -purpose sslserver "${verify_identity[@]}" -untrusted "$1" "$1" >/dev/null 2>&1
}

protocol_is_self_signed() {
  local subject issuer
  subject=$(openssl x509 -in "$1" -noout -subject -nameopt RFC2253 2>/dev/null) || return 1
  issuer=$(openssl x509 -in "$1" -noout -issuer -nameopt RFC2253 2>/dev/null) || return 1
  [[ "${subject#*=}" == "${issuer#*=}" ]]
}

protocol_reuse_self_signed() {
  local certificate="$1" key="$2"
  protocol_is_self_signed "$certificate" && protocol_pair_matches "$certificate" "$key" &&
    protocol_has_san "$certificate" &&
    openssl verify -check_ss_sig -purpose sslserver "${verify_identity[@]}" \
      -trusted "$certificate" "$certificate" >/dev/null 2>&1
}

protocol_uuid() {
  local hex
  hex=$(openssl rand -hex 16) || return 1
  printf '%s-%s-4%s-8%s-%s\n' "${hex:0:8}" "${hex:8:4}" "${hex:13:3}" "${hex:17:3}" "${hex:20:12}"
}

protocol_link_host() {
  if [[ "$host" == *:* ]]; then printf '[%s]' "$host"; else printf '%s' "$host"; fi
}

write_core_config() {
  chmod 0600 "$work/inbound.json"
  build_core_config "$work/inbound.json" "$work/config.json"
}

prepare_reality() {
  local uuid= private_key= public_key= short_id= keypair
  local uuid_pattern='^[a-fA-F0-9]{8}(-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$'
  local key_pattern='^[A-Za-z0-9_-]{43}$'
  local flow=xtls-rprx-vision
  if [[ -n "$previous" && -f "$previous/reality-public-key" ]]; then
    uuid=$(jq -er '.inbounds[0] | select(.type == "vless") | .users[0].uuid' "$previous/config.json")
    private_key=$(jq -er '.inbounds[0].tls.reality.private_key' "$previous/config.json")
    public_key=$(<"$previous/reality-public-key")
    short_id=$(jq -er '.inbounds[0].tls.reality.short_id[0]' "$previous/config.json")
    [[ "$uuid" =~ $uuid_pattern && "$private_key" =~ $key_pattern && "$public_key" =~ $key_pattern && "$short_id" =~ ^[a-fA-F0-9]{16}$ ]] || die '已有 REALITY 凭据无效'
  else
    ensure_core
    uuid=$(protocol_uuid) || die '生成 VLESS UUID 失败'
    keypair=$(GOMEMLIMIT="$RXUI_CORE_GOMEMLIMIT" "$core_bin" generate reality-keypair) || die '生成 REALITY 密钥失败'
    private_key=$(sed -n 's/^PrivateKey:[[:space:]]*//p' <<< "$keypair")
    public_key=$(sed -n 's/^PublicKey:[[:space:]]*//p' <<< "$keypair")
    [[ "$private_key" =~ $key_pattern && "$public_key" =~ $key_pattern ]] || die 'sing-box 返回了无效的 REALITY 密钥'
    short_id=$(openssl rand -hex 8) || die '生成 REALITY Short ID 失败'
  fi

  printf '%s\n' "$public_key" > "$work/reality-public-key"
  printf '%s' "$uuid" > "$work/.vless-uuid"
  printf '%s' "$private_key" > "$work/.reality-private"
  jq -n --arg node_id "$node_id" --arg listen "$listen" --argjson port "$port" --arg sni "$sni" --arg flow "$flow" \
    --rawfile uuid "$work/.vless-uuid" --rawfile private_key "$work/.reality-private" --arg short_id "$short_id" '{
      type: "vless", tag: $node_id, listen: $listen, listen_port: $port,
      users: [{name: $node_id, uuid: $uuid, flow: $flow}],
      tls: {enabled: true, server_name: $sni, reality: {
        enabled: true, handshake: {server: $sni, server_port: 443}, private_key: $private_key, short_id: [$short_id]
      }}
    }' > "$work/inbound.json" || die '生成 VLESS + REALITY 配置失败'
  rm -f -- "$work/.vless-uuid" "$work/.reality-private"
  tls_mode=reality
  share_uri="vless://$uuid@$(protocol_link_host):$public_port?encryption=none&flow=$flow&security=reality&type=tcp&fp=chrome&sni=$(protocol_uri_encode "$sni")&pbk=$public_key&sid=$short_id#$(protocol_uri_encode "$name")"
}

prepare_protocol() {
  local password='' uuid='' previous_config='' previous_cert='' previous_key=''
  local cert_san san_marker identity query pin
  local -a verify_identity
  case "$protocol" in
    vless) prepare_reality; return ;;
    hysteria2|tuic|anytls) ;;
    *) die '不支持此部署协议。' ;;
  esac
  protocol_certificate_options
  if [[ -n "${previous:-}" ]]; then
    previous_config="$previous/config.json"
    previous_cert="$previous/cert.pem"
    previous_key="$previous/key.pem"
    if [[ -f "$previous_config" ]]; then
      password=$(jq -er --arg protocol "$protocol" '
        .inbounds[0] | select(.type == $protocol) | .users[0].password
        | select(type == "string" and (length >= 1 and length <= 512) and (test("[[:cntrl:]]") | not))
      ' "$previous_config" 2>/dev/null) || password=''
      if [[ "$protocol" == tuic ]]; then
        uuid=$(jq -er '.inbounds[0] | select(.type == "tuic") | .users[0].uuid // empty' "$previous_config" 2>/dev/null) || uuid=''
      fi
    fi
  fi
  [[ -n "$password" ]] || password=$(openssl rand -hex 24) || die '生成节点密码失败。'
  if [[ "$protocol" == tuic && ! "$uuid" =~ ^[a-fA-F0-9]{8}(-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$ ]]; then
    uuid=$(protocol_uuid) || die '生成 TUIC UUID 失败。'
  fi

  tls_mode=trusted
  if [[ -n "${cert_input:-}" || -n "${key_input:-}" ]]; then
    [[ -f "${cert_input:-}" && -f "${key_input:-}" ]] || die '请同时提供证书链和私钥文件。'
    cp -- "$cert_input" "$work/cert.pem" || die '复制证书失败。'
    (umask 077; openssl pkey -in "$key_input" -passin pass: -out "$work/key.pem" 2>/dev/null) ||
      die '无法读取私钥，请确认文件是未加密的 PEM 私钥。'
    protocol_pair_matches "$work/cert.pem" "$work/key.pem" || die '证书与私钥不匹配。'
    protocol_verify_trusted "$work/cert.pem" || die '证书未受系统信任、已过期或 SAN 与 TLS SNI 不匹配。'
  elif [[ -n "$previous_cert" ]] && protocol_pair_matches "$previous_cert" "$previous_key" &&
    protocol_verify_trusted "$previous_cert"; then
    cp -- "$previous_cert" "$work/cert.pem" && cp -- "$previous_key" "$work/key.pem" || die '保留证书失败。'
  else
    [[ "$protocol" == hysteria2 ]] || die 'TUIC 和 AnyTLS 需要与 TLS SNI 匹配且受信任的证书链及私钥。'
    if [[ -f "$previous_cert" ]] && ! protocol_is_self_signed "$previous_cert"; then
      die '已有证书无效，请重新提供受信任的证书链和私钥。'
    fi
    tls_mode=self-signed
    if [[ -n "$previous_cert" ]] && protocol_reuse_self_signed "$previous_cert" "$previous_key"; then
      cp -- "$previous_cert" "$work/cert.pem" && cp -- "$previous_key" "$work/key.pem" || die '保留证书失败。'
    else
      cat > "$scratch/openssl.cnf" <<EOF_OSSL
[req]
distinguished_name = dn
x509_extensions = v3_ext
prompt = no

[dn]
CN = Rx-ui

[v3_ext]
subjectAltName = $cert_san
basicConstraints = critical,CA:FALSE
keyUsage = critical,digitalSignature
extendedKeyUsage = serverAuth
EOF_OSSL
      openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -nodes -sha256 -days 365 \
        -config "$scratch/openssl.cnf" -extensions v3_ext \
        -keyout "$work/key.pem" -out "$work/cert.pem" >/dev/null 2>&1 || die '生成 TLS 自签证书失败。'
    fi
  fi
  chmod 600 "$work/cert.pem" "$work/key.pem" || die '设置证书文件权限失败。'

  # Keep credentials out of jq's process arguments.
  (umask 077; printf '%s' "$password" > "$work/.node-password") || die '暂存节点密码失败。'
  if ! (umask 077; jq -n --arg protocol "$protocol" --arg node_id "$node_id" --arg listen "$listen" \
    --argjson port "$port" --arg uuid "$uuid" --rawfile password "$work/.node-password" \
    --rawfile certificate "$work/cert.pem" --rawfile key "$work/key.pem" '
    def lines: split("\n") | map(rtrimstr("\r")) | map(select(length > 0));
    {
      type: $protocol, tag: $node_id, listen: $listen, listen_port: $port,
      users: [{name: $node_id, password: $password}],
      tls: {enabled: true, certificate: ($certificate | lines), key: ($key | lines)}
    } | if $protocol == "tuic" then
      .users[0].uuid = $uuid | .tls.alpn = ["h3"] | .congestion_control = "cubic"
    else . end' > "$work/inbound.json"); then
    rm -f -- "$work/.node-password"
    die '生成 sing-box 配置失败。'
  fi
  rm -f -- "$work/.node-password"

  identity=$(protocol_uri_encode "$password") || die '编码节点凭据失败。'
  query=$(protocol_uri_encode "$sni") || die '编码节点 SNI 失败。'
  query="sni=$query"
  if [[ "$protocol" == tuic ]]; then
    identity="$uuid:$identity"
    query="$query&alpn=h3&congestion_control=cubic"
  elif [[ "$tls_mode" == self-signed ]]; then
    pin=$(openssl x509 -in "$work/cert.pem" -noout -fingerprint -sha256 | cut -d= -f2 | tr -d ':' | tr 'A-F' 'a-f')
    [[ "$pin" =~ ^[a-f0-9]{64}$ ]] || die '生成 TLS 证书指纹失败。'
    query="$query&insecure=1&pinSHA256=$pin"
  fi
  share_uri=$(protocol_uri_encode "$name") || die '编码节点名称失败。'
  share_uri="$protocol://$identity@$(protocol_link_host):$public_port/?$query#$share_uri"
}

# Requires Bash, Linux procfs, and globals root, core_bin, active_config,
# backend, port and protocol. Service template paths are installer-validated.
rxui_core_service=rxui-core
rxui_core_service_marker='# Managed by the Rx-ui standalone core installer.'
rxui_core_systemd_unit="/etc/systemd/system/$rxui_core_service.service"
rxui_core_openrc_unit="/etc/init.d/$rxui_core_service"

rxui_core_backend_error() {
  printf '%s\n' "$*" >&2
  return 1
}

rxui_core_systemd_active() {
  [[ -d /run/systemd/system ]] && command -v systemctl >/dev/null &&
    systemctl show --property=Version --value >/dev/null 2>&1
}

rxui_core_openrc_active() {
  [[ -f /run/openrc/softlevel ]] && command -v openrc-run >/dev/null &&
    command -v supervise-daemon >/dev/null && command -v rc-service >/dev/null &&
    command -v rc-update >/dev/null
}

resolve_backend() {
  if [[ "$backend" == auto ]]; then
    if rxui_core_systemd_active; then
      backend=systemd
    elif rxui_core_openrc_active; then
      backend=openrc
    else
      backend=background
    fi
  fi
  case "$backend" in
    systemd) rxui_core_systemd_active || rxui_core_backend_error '系统的 systemd 服务管理器不可用。' ;;
    openrc) rxui_core_openrc_active || rxui_core_backend_error '系统的 OpenRC 服务管理器不可用。' ;;
    background) command -v nohup >/dev/null || rxui_core_backend_error '后台模式需要 nohup。' ;;
    *) rxui_core_backend_error '服务模式必须为 auto、systemd、openrc 或 background。' ;;
  esac
}

rxui_core_owned_unit() {
  [[ -f "$1" && ! -L "$1" ]] && grep -Fqx "$rxui_core_service_marker" "$1" || return 1
  case "$1" in
    "$rxui_core_systemd_unit") grep -Fqx "ExecStart=$core_bin run -c $active_config" "$1" ;;
    "$rxui_core_openrc_unit")
      grep -Fqx "command=$core_bin" "$1" &&
        grep -Fqx "command_args=\"run -c $active_config\"" "$1"
      ;;
    *) return 1 ;;
  esac
}

rxui_core_guard_unit_path() {
  local unit=$1 fragment
  if [[ -e "$unit" || -L "$unit" ]]; then
    rxui_core_owned_unit "$unit" || rxui_core_backend_error "发现同名服务，无法确认由此安装器管理：$unit"
  elif [[ "$backend" == systemd ]]; then
    fragment=$(systemctl show --property=FragmentPath --value "$rxui_core_service.service" 2>/dev/null) || return 1
    [[ -z "$fragment" ]] || rxui_core_backend_error "发现同名服务，无法确认由此安装器管理：$fragment"
  fi
}

install_backend() {
  local unit staged interpreter limit hardening=""
  limit=${RXUI_CORE_GOMEMLIMIT:-32MiB}
  if [[ "$limit" != off && ! "$limit" =~ ^[0-9]+(B|KiB|MiB|GiB|TiB)?$ ]]; then
    rxui_core_backend_error 'RXUI_CORE_GOMEMLIMIT 格式无效。'
    return 1
  fi
  case "$backend" in
    systemd) unit=$rxui_core_systemd_unit ;;
    openrc) unit=$rxui_core_openrc_unit ;;
    background) return 0 ;;
    *) return 1 ;;
  esac

  rxui_core_guard_unit_path "$unit" || return 1
  staged=$(mktemp "$unit.XXXXXX") || return 1
  if [[ "$backend" == systemd ]]; then
    # Mount namespace protections need privileges some systemd containers lack.
    if command -v systemd-detect-virt >/dev/null && ! systemd-detect-virt --quiet --container; then
      hardening='ProtectSystem=full'
      case "$root" in
        /home|/home/*|/root|/root/*|/run/user|/run/user/*) ;;
        *) hardening+=$'\nProtectHome=true' ;;
      esac
    fi
    if ! cat >"$staged" <<EOF_SYSTEMD
$rxui_core_service_marker
[Unit]
Description=Rx-ui Standalone Core
After=network.target
Wants=network.target

[Service]
Type=simple
WorkingDirectory=$root
ExecStart=$core_bin run -c $active_config
Environment="GOMEMLIMIT=$limit"
UMask=0077
NoNewPrivileges=true
$hardening
Restart=on-failure
RestartSec=3
TimeoutStopSec=10

[Install]
WantedBy=multi-user.target
EOF_SYSTEMD
    then
      rm -f -- "$staged"
      return 1
    fi
    if ! chmod 0644 "$staged" || ! mv -f -- "$staged" "$unit"; then
      rm -f -- "$staged"
      return 1
    fi
    systemctl daemon-reload && systemctl enable "$rxui_core_service.service"
  else
    interpreter=$(command -v openrc-run) || { rm -f -- "$staged"; return 1; }
    if ! cat >"$staged" <<EOF_OPENRC
#!$interpreter
$rxui_core_service_marker
description="Rx-ui Standalone Core"
command=$core_bin
command_args="run -c $active_config"
directory=$root
pidfile=$root/openrc.pid
supervisor=supervise-daemon
respawn_delay=3
output_log=$root/service.log
error_log=$root/service.log
umask=0077
export GOMEMLIMIT='$limit'

depend() {
  after networking
  use net
}

start_pre() {
  checkpath --file --mode 0600 "\$output_log"
}
EOF_OPENRC
    then
      rm -f -- "$staged"
      return 1
    fi
    if ! chmod 0755 "$staged" || ! mv -f -- "$staged" "$unit"; then
      rm -f -- "$staged"
      return 1
    fi
    rc-update add "$rxui_core_service" default
  fi
}

rxui_core_process_starttime() {
  local pid=$1 stat
  local -a fields
  [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
  IFS= read -r stat 2>/dev/null <"/proc/$pid/stat" || return 1
  read -r -a fields <<< "${stat##*) }"
  [[ "${fields[0]:-Z}" != Z && "${fields[0]:-X}" != X && "${fields[19]:-}" =~ ^[0-9]+$ ]] || return 1
  printf '%s\n' "${fields[19]}"
}

rxui_core_process_matches() {
  local pid=$1 executable
  local -a args
  [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
  executable=$(readlink "/proc/$pid/exe" 2>/dev/null) || return 1
  [[ "${executable% (deleted)}" == "$core_bin" ]] || return 1
  mapfile -d '' -t args 2>/dev/null <"/proc/$pid/cmdline" || return 1
  [[ "${args[1]:-}" == run && "${args[2]:-}" == -c && "${args[3]:-}" == "$active_config" ]] || return 1
  rxui_core_process_starttime "$pid" >/dev/null
}

rxui_core_background_pid() {
  local pid saved_start saved_boot extra started boot
  read -r pid saved_start saved_boot extra 2>/dev/null <"$root/background.pid" || return 1
  [[ -z "$extra" ]] || return 1
  IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
  [[ "$boot" == "$saved_boot" ]] || return 1
  started=$(rxui_core_process_starttime "$pid") || return 1
  [[ "$started" == "$saved_start" ]] && rxui_core_process_matches "$pid" || return 1
  printf '%s\n' "$pid"
}

rxui_core_openrc_pid() {
  local supervisor_pid executable children pid
  local -a supervisor_args
  rxui_core_owned_unit "$rxui_core_openrc_unit" || return 1
  IFS= read -r supervisor_pid 2>/dev/null <"$root/openrc.pid" || return 1
  [[ "$supervisor_pid" =~ ^[1-9][0-9]*$ ]] || return 1
  executable=$(readlink "/proc/$supervisor_pid/exe" 2>/dev/null) || return 1
  [[ "${executable##*/}" == supervise-daemon ]] || return 1
  mapfile -d '' -t supervisor_args 2>/dev/null <"/proc/$supervisor_pid/cmdline" || return 1
  [[ "${supervisor_args[1]:-}" == "$rxui_core_service" ]] || return 1
  # /proc/.../children has no trailing newline.
  children=$(cat "/proc/$supervisor_pid/task/$supervisor_pid/children" 2>/dev/null) || return 1
  for pid in $children; do
    if rxui_core_process_matches "$pid"; then
      printf '%s\n' "$pid"
      return 0
    fi
  done
  return 1
}

backend_pid() {
  local pid
  case "$backend" in
    systemd)
      rxui_core_owned_unit "$rxui_core_systemd_unit" || return 1
      pid=$(systemctl show --property=MainPID --value "$rxui_core_service.service" 2>/dev/null) || return 1
      rxui_core_process_matches "$pid" || return 1
      printf '%s\n' "$pid"
      ;;
    openrc) rxui_core_openrc_pid ;;
    background) rxui_core_background_pid ;;
    *) return 1 ;;
  esac
}

start_backend() {
  local pid started boot new_pidfile
  case "$backend" in
    systemd)
      rxui_core_owned_unit "$rxui_core_systemd_unit" &&
        systemctl start "$rxui_core_service.service"
      ;;
    openrc)
      rxui_core_owned_unit "$rxui_core_openrc_unit" &&
        rc-service "$rxui_core_service" start
      ;;
    background)
      if backend_pid >/dev/null; then
        return 0
      fi
      IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
      new_pidfile=$(mktemp "$root/background.pid.XXXXXX") || return 1
      (
        umask 077
        cd "$root" || exit 1
        export GOMEMLIMIT="${RXUI_CORE_GOMEMLIMIT:-32MiB}"
        exec nohup "$core_bin" run -c "$active_config" >>"$root/service.log" 2>&1 </dev/null
      ) &
      pid=$!
      started=$(rxui_core_process_starttime "$pid") || { rm -f -- "$new_pidfile"; return 1; }
      if ! printf '%s %s %s\n' "$pid" "$started" "$boot" >"$new_pidfile" || ! mv -f -- "$new_pidfile" "$root/background.pid"; then
        rm -f -- "$new_pidfile"
        if [[ "$(rxui_core_process_starttime "$pid" || true)" == "$started" ]]; then
          kill -TERM "$pid" 2>/dev/null || true
        fi
        return 1
      fi
      ;;
    *) return 1 ;;
  esac
}

stop_backend() {
  local pid i
  case "$backend" in
    systemd)
      rxui_core_guard_unit_path "$rxui_core_systemd_unit" || return 1
      if rxui_core_owned_unit "$rxui_core_systemd_unit"; then
        systemctl stop "$rxui_core_service.service"
      fi
      ;;
    openrc)
      rxui_core_guard_unit_path "$rxui_core_openrc_unit" || return 1
      if rxui_core_owned_unit "$rxui_core_openrc_unit"; then
        rc-service --ifstarted "$rxui_core_service" stop
      fi
      ;;
    background)
      if pid=$(backend_pid); then
        kill -TERM "$pid" 2>/dev/null || true
        for ((i=0; i<20; i++)); do
          [[ "$(backend_pid || true)" == "$pid" ]] || break
          sleep 0.2
        done
        if [[ "$(backend_pid || true)" == "$pid" ]]; then
          kill -KILL "$pid" 2>/dev/null || true
          for ((i=0; i<10; i++)); do
            [[ "$(backend_pid || true)" == "$pid" ]] || break
            sleep 0.2
          done
        fi
        if [[ "$(backend_pid || true)" == "$pid" ]]; then
          rxui_core_backend_error '无法停止独立内核进程。'
          return 1
        fi
      fi
      rm -f -- "$root/background.pid"
      ;;
    *) return 1 ;;
  esac
}

disable_backend() {
  local services
  case "$backend" in
    systemd)
      rxui_core_guard_unit_path "$rxui_core_systemd_unit" || return 1
      if rxui_core_owned_unit "$rxui_core_systemd_unit"; then
        systemctl disable "$rxui_core_service.service"
      fi
      ;;
    openrc)
      rxui_core_guard_unit_path "$rxui_core_openrc_unit" || return 1
      if rxui_core_owned_unit "$rxui_core_openrc_unit"; then
        services=$(rc-update show default) || return 1
        if awk -v service="$rxui_core_service" '$1 == service {found=1} END {exit !found}' <<< "$services"; then
          rc-update del "$rxui_core_service" default
        fi
      fi
      ;;
    background) return 0 ;;
    *) return 1 ;;
  esac
}

rxui_core_listens() {
  local pid=$1 network hex target inode fd
  local -a socket_tables=()
  network=$(protocol_network)
  printf -v hex '%04X' "$port" || return 1
  for target in "/proc/$pid/net/$network" "/proc/$pid/net/${network}6"; do
    if [[ -r "$target" ]]; then
      socket_tables+=("$target")
    fi
  done
  [[ "${#socket_tables[@]}" -gt 0 ]] || return 1

  local inodes
  inodes=$(awk -v port="$hex" -v network="$network" '
    $4 == "0A" || network == "udp" {
      split($2, address, ":")
      if (toupper(address[2]) == port && $10 ~ /^[1-9][0-9]*$/) print $10
    }' "${socket_tables[@]}" 2>/dev/null) || return 1
  [[ -n "$inodes" ]] || return 1
  for fd in "/proc/$pid/fd/"*; do
    target=$(readlink "$fd" 2>/dev/null) || continue
    if [[ "$target" =~ ^socket:\[([0-9]+)\]$ ]]; then
      inode=${BASH_REMATCH[1]}
      if grep -Fxq "$inode" <<< "$inodes"; then
        return 0
      fi
    fi
  done
  return 1
}

verify_backend() {
  local pid last="" i
  for ((i=0; i<40; i++)); do
    if pid=$(backend_pid) && rxui_core_listens "$pid"; then
      if [[ "$last" == "$pid" ]]; then
        return 0
      fi
      last=$pid
    else
      last=""
    fi
    sleep 0.25
  done
  rxui_core_backend_error "独立内核未能在端口 $port 成功监听。"
}

rxui_chain_service=rxui-core-chain
rxui_chain_systemd_unit="/etc/systemd/system/$rxui_chain_service.service"
rxui_chain_openrc_unit="/etc/init.d/$rxui_chain_service"

write_chain_sync_runner() {
  local staged="$scratch/chain-sync.sh" limit=${RXUI_CORE_GOMEMLIMIT:-32MiB}
  cat >"$staged" <<EOF_CHAIN_RUNNER
#!/usr/bin/env bash
set -uo pipefail
umask 077

root='$root'
core_bin='$core_bin'
active_config='$active_config'
limit='$limit'
service_name='$rxui_core_service'

process_starttime() {
  local pid=\$1 stat
  local -a fields
  [[ "\$pid" =~ ^[1-9][0-9]*\$ ]] || return 1
  IFS= read -r stat 2>/dev/null <"/proc/\$pid/stat" || return 1
  read -r -a fields <<< "\${stat##*) }"
  [[ "\${fields[0]:-Z}" != Z && "\${fields[0]:-X}" != X && "\${fields[19]:-}" =~ ^[0-9]+\$ ]] || return 1
  printf '%s\n' "\${fields[19]}"
}

process_matches() {
  local pid=\$1 executable
  local -a args
  [[ "\$pid" =~ ^[1-9][0-9]*\$ ]] || return 1
  executable=\$(readlink "/proc/\$pid/exe" 2>/dev/null) || return 1
  [[ "\${executable% (deleted)}" == "\$core_bin" ]] || return 1
  mapfile -d '' -t args 2>/dev/null <"/proc/\$pid/cmdline" || return 1
  [[ "\${args[1]:-}" == run && "\${args[2]:-}" == -c && "\${args[3]:-}" == "\$active_config" ]] || return 1
  process_starttime "\$pid" >/dev/null
}

background_pid() {
  local pid saved_start saved_boot extra started boot
  read -r pid saved_start saved_boot extra 2>/dev/null <"\$root/background.pid" || return 1
  [[ -z "\$extra" ]] || return 1
  IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
  [[ "\$boot" == "\$saved_boot" ]] || return 1
  started=\$(process_starttime "\$pid") || return 1
  [[ "\$started" == "\$saved_start" ]] && process_matches "\$pid" || return 1
  printf '%s\n' "\$pid"
}

restart_core() {
  local mode=\$1 pid i boot started new_pidfile
  case "\$mode" in
    systemd) systemctl restart "\$service_name.service" ;;
    openrc) rc-service "\$service_name" restart ;;
    background)
      if pid=\$(background_pid); then
        kill -TERM "\$pid" 2>/dev/null || true
        for ((i=0; i<20; i++)); do
          [[ "\$(background_pid || true)" == "\$pid" ]] || break
          sleep 0.2
        done
        if [[ "\$(background_pid || true)" == "\$pid" ]]; then
          kill -KILL "\$pid" 2>/dev/null || true
          sleep 0.2
        fi
      fi
      rm -f -- "\$root/background.pid"
      IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
      new_pidfile=\$(mktemp "\$root/background.pid.XXXXXX") || return 1
      (
        umask 077
        cd "\$root" || exit 1
        export GOMEMLIMIT="\$limit"
        exec nohup "\$core_bin" run -c "\$active_config" >>"\$root/service.log" 2>&1 </dev/null
      ) &
      pid=\$!
      started=\$(process_starttime "\$pid") || { rm -f -- "\$new_pidfile"; return 1; }
      printf '%s %s %s\n' "\$pid" "\$started" "\$boot" >"\$new_pidfile" &&
        mv -f -- "\$new_pidfile" "\$root/background.pid"
      ;;
    *) return 1 ;;
  esac
}

sync_once() {
  local cur_dir state_file sync_url sync_token node_id cur_rev encoded_id tmp http_code new_rev paired mode lock
  cur_dir=\$(readlink -f "\$root/current" 2>/dev/null) || return 0
  state_file="\$cur_dir/chain-sync.json"
  [[ -f "\$state_file" && -f "\$cur_dir/inbound.json" && -f "\$cur_dir/node.json" ]] || return 0
  sync_url=\$(jq -er '.syncUrl // empty' "\$state_file" 2>/dev/null) || return 0
  sync_token=\$(jq -er '.syncToken // empty' "\$state_file" 2>/dev/null) || return 0
  node_id=\$(jq -r '.nodeId // empty' "\$state_file" 2>/dev/null) || node_id=
  cur_rev=\$(jq -r '.revision // "unpaired"' "\$state_file" 2>/dev/null) || cur_rev=unpaired
  mode=\$(jq -er '.backend // empty' "\$cur_dir/node.json" 2>/dev/null) || return 0

  tmp=\$(mktemp -d "\$root/.chain-poll.XXXXXX") || return 0
  printf 'Authorization: Bearer %s\n' "\$sync_token" > "\$tmp/headers"
  encoded_id=\$(printf '%s' "\$node_id" | jq -sRr @uri)
  http_code=\$(curl -q -sS --connect-timeout 8 --max-time 15 \
    --header "@\$tmp/headers" --output "\$tmp/resp.json" --write-out '%{http_code}' \
    --url "\${sync_url}?nodeId=\${encoded_id}" 2>/dev/null) || { rm -rf -- "\$tmp"; return 0; }
  if [[ "\$http_code" != 200 ]]; then
    rm -rf -- "\$tmp"
    return 0
  fi

  new_rev=\$(jq -er '.revision | select(type == "string" and length > 0)' "\$tmp/resp.json" 2>/dev/null) || { rm -rf -- "\$tmp"; return 0; }
  paired=\$(jq -r 'if .paired == true then "true" else "false" end' "\$tmp/resp.json" 2>/dev/null) || paired=false
  if [[ "\$new_rev" == "\$cur_rev" ]]; then
    rm -rf -- "\$tmp"
    return 0
  fi

  lock="\$root/.installer-lock"
  if ! mkdir -m 0700 -- "\$lock" 2>/dev/null; then
    rm -rf -- "\$tmp"
    return 0
  fi

  cur_dir=\$(readlink -f "\$root/current" 2>/dev/null || true)
  if [[ -n "\$cur_dir" && -f "\$cur_dir/inbound.json" && -f "\$cur_dir/chain-sync.json" ]]; then
    if [[ "\$paired" == true ]] && jq -e '.outbound | select(type == "object" and .tag == "chain-exit")' "\$tmp/resp.json" > "\$lock/outbound.json" 2>/dev/null; then
      jq --slurpfile outbound "\$lock/outbound.json" '{
        log: {level: "info"},
        inbounds: [.],
        outbounds: [\$outbound[0], {type: "direct", tag: "direct"}],
        dns: {servers: [{type: "local", tag: "system"}]},
        route: {
          final: "chain-exit",
          default_domain_resolver: "system",
          rules: [{ip_is_private: true, action: "reject"}]
        }
      }' "\$cur_dir/inbound.json" > "\$lock/config.json" 2>/dev/null || true
    else
      jq '{
        log: {level: "info"},
        inbounds: [.],
        outbounds: [{type: "direct", tag: "direct"}],
        dns: {servers: [{type: "local", tag: "system"}]},
        route: {final: "direct", rules: [{inbound: [.tag], action: "reject"}]}
      }' "\$cur_dir/inbound.json" > "\$lock/config.json" 2>/dev/null || true
    fi

    if [[ -s "\$lock/config.json" ]] && GOMEMLIMIT="\$limit" "\$core_bin" check -c "\$lock/config.json" >/dev/null 2>&1; then
      chmod 0600 "\$lock/config.json"
      if [[ -f "\$lock/outbound.json" ]]; then
        chmod 0600 "\$lock/outbound.json"
        cp -f -- "\$lock/outbound.json" "\$cur_dir/chain-outbound.json"
      else
        rm -f -- "\$cur_dir/chain-outbound.json"
      fi
      mv -f -- "\$lock/config.json" "\$cur_dir/config.json"
      if restart_core "\$mode"; then
        jq --arg rev "\$new_rev" '.revision = \$rev' "\$cur_dir/chain-sync.json" > "\$lock/chain-sync.json" &&
          chmod 0600 "\$lock/chain-sync.json" &&
          mv -f -- "\$lock/chain-sync.json" "\$cur_dir/chain-sync.json"
      fi
    fi
  fi

  rm -rf -- "\$lock" "\$tmp"
}

while true; do
  sync_once
  rev=\$(jq -r '.revision // "unpaired"' "\$root/current/chain-sync.json" 2>/dev/null || printf 'unpaired')
  if [[ "\$rev" == "unpaired" ]]; then
    sleep 5
  else
    sleep 45
  fi
done
EOF_CHAIN_RUNNER
  chmod 0700 "$staged"
  mv -f -- "$staged" "$root/chain-sync.sh"
}

rxui_chain_owned_unit() {
  [[ -f "$1" && ! -L "$1" ]] && grep -Fqx "$rxui_core_service_marker" "$1" || return 1
  case "$1" in
    "$rxui_chain_systemd_unit") grep -Fqx "ExecStart=/bin/bash $root/chain-sync.sh" "$1" ;;
    "$rxui_chain_openrc_unit")
      grep -Fqx "command=/bin/bash" "$1" &&
        grep -Fqx "command_args=\"$root/chain-sync.sh\"" "$1"
      ;;
    *) return 1 ;;
  esac
}

rxui_chain_process_matches() {
  local pid=$1
  local -a args
  [[ "$pid" =~ ^[1-9][0-9]*$ ]] || return 1
  mapfile -d '' -t args 2>/dev/null <"/proc/$pid/cmdline" || return 1
  [[ "${args[1]:-}" == "$root/chain-sync.sh" ]] || return 1
  rxui_core_process_starttime "$pid" >/dev/null
}

rxui_chain_background_pid() {
  local pid saved_start saved_boot extra started boot
  read -r pid saved_start saved_boot extra 2>/dev/null <"$root/chain-sync.pid" || return 1
  [[ -z "$extra" ]] || return 1
  IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
  [[ "$boot" == "$saved_boot" ]] || return 1
  started=$(rxui_core_process_starttime "$pid") || return 1
  [[ "$started" == "$saved_start" ]] && rxui_chain_process_matches "$pid" || return 1
  printf '%s\n' "$pid"
}

install_chain_sync() {
  local unit staged interpreter
  case "$backend" in
    systemd) unit=$rxui_chain_systemd_unit ;;
    openrc) unit=$rxui_chain_openrc_unit ;;
    background) return 0 ;;
    *) return 1 ;;
  esac
  if [[ -e "$unit" || -L "$unit" ]]; then
    rxui_chain_owned_unit "$unit" || return 1
  fi
  staged=$(mktemp "$unit.XXXXXX") || return 1
  if [[ "$backend" == systemd ]]; then
    if ! cat >"$staged" <<EOF_CHAIN_SYSTEMD
$rxui_core_service_marker
[Unit]
Description=Rx-ui Standalone Chain Sync
After=network.target $rxui_core_service.service
Wants=network.target

[Service]
Type=simple
WorkingDirectory=$root
ExecStart=/bin/bash $root/chain-sync.sh
UMask=0077
Restart=always
RestartSec=5
TimeoutStopSec=5

[Install]
WantedBy=multi-user.target
EOF_CHAIN_SYSTEMD
    then
      rm -f -- "$staged"
      return 1
    fi
    if ! chmod 0644 "$staged" || ! mv -f -- "$staged" "$unit"; then
      rm -f -- "$staged"
      return 1
    fi
    systemctl daemon-reload && systemctl enable "$rxui_chain_service.service" >/dev/null 2>&1
  else
    interpreter=$(command -v openrc-run) || { rm -f -- "$staged"; return 1; }
    if ! cat >"$staged" <<EOF_CHAIN_OPENRC
#!$interpreter
$rxui_core_service_marker
description="Rx-ui Standalone Chain Sync"
command=/bin/bash
command_args="$root/chain-sync.sh"
directory=$root
pidfile=$root/chain-openrc.pid
supervisor=supervise-daemon
respawn_delay=5
output_log=$root/chain-sync.log
error_log=$root/chain-sync.log
umask=0077

depend() {
  after networking
  use net
}

start_pre() {
  checkpath --file --mode 0600 "\$output_log"
}
EOF_CHAIN_OPENRC
    then
      rm -f -- "$staged"
      return 1
    fi
    if ! chmod 0755 "$staged" || ! mv -f -- "$staged" "$unit"; then
      rm -f -- "$staged"
      return 1
    fi
    rc-update add "$rxui_chain_service" default >/dev/null 2>&1
  fi
}

start_chain_sync() {
  local pid started boot new_pidfile
  case "$backend" in
    systemd)
      rxui_chain_owned_unit "$rxui_chain_systemd_unit" &&
        systemctl restart "$rxui_chain_service.service"
      ;;
    openrc)
      rxui_chain_owned_unit "$rxui_chain_openrc_unit" &&
        rc-service "$rxui_chain_service" restart
      ;;
    background)
      if rxui_chain_background_pid >/dev/null; then
        return 0
      fi
      IFS= read -r boot </proc/sys/kernel/random/boot_id || return 1
      new_pidfile=$(mktemp "$root/chain-sync.pid.XXXXXX") || return 1
      (
        umask 077
        cd "$root" || exit 1
        exec nohup /bin/bash "$root/chain-sync.sh" >>"$root/chain-sync.log" 2>&1 </dev/null
      ) &
      pid=$!
      started=$(rxui_core_process_starttime "$pid") || { rm -f -- "$new_pidfile"; return 1; }
      if ! printf '%s %s %s\n' "$pid" "$started" "$boot" >"$new_pidfile" || ! mv -f -- "$new_pidfile" "$root/chain-sync.pid"; then
        rm -f -- "$new_pidfile"
        kill -TERM "$pid" 2>/dev/null || true
        return 1
      fi
      ;;
    *) return 1 ;;
  esac
}

stop_chain_sync() {
  local pid i
  case "$backend" in
    systemd)
      if rxui_chain_owned_unit "$rxui_chain_systemd_unit"; then
        systemctl stop "$rxui_chain_service.service" >/dev/null 2>&1 || true
      fi
      ;;
    openrc)
      if rxui_chain_owned_unit "$rxui_chain_openrc_unit"; then
        rc-service --ifstarted "$rxui_chain_service" stop >/dev/null 2>&1 || true
      fi
      ;;
    background)
      if pid=$(rxui_chain_background_pid); then
        kill -TERM "$pid" 2>/dev/null || true
        for ((i=0; i<15; i++)); do
          [[ "$(rxui_chain_background_pid || true)" == "$pid" ]] || break
          sleep 0.2
        done
        if [[ "$(rxui_chain_background_pid || true)" == "$pid" ]]; then
          kill -KILL "$pid" 2>/dev/null || true
        fi
      fi
      rm -f -- "$root/chain-sync.pid"
      ;;
  esac
}

disable_chain_sync() {
  local services
  case "$backend" in
    systemd)
      if rxui_chain_owned_unit "$rxui_chain_systemd_unit"; then
        systemctl disable "$rxui_chain_service.service" >/dev/null 2>&1 || true
        rm -f -- "$rxui_chain_systemd_unit"
        systemctl daemon-reload >/dev/null 2>&1 || true
      fi
      ;;
    openrc)
      if rxui_chain_owned_unit "$rxui_chain_openrc_unit"; then
        services=$(rc-update show default 2>/dev/null || true)
        if awk -v service="$rxui_chain_service" '$1 == service {found=1} END {exit !found}' <<< "$services"; then
          rc-update del "$rxui_chain_service" default >/dev/null 2>&1 || true
        fi
        rm -f -- "$rxui_chain_openrc_unit"
      fi
      ;;
  esac
  rm -f -- "$root/chain-sync.sh"
}

main
