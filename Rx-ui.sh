#!/usr/bin/env bash

red='\033[0;31m'
green='\033[0;32m'
yellow='\033[0;33m'
plain='\033[0m'

APP_NAME="rx-ui"
SCRIPT_VERSION="v1.1.11"
APP_DIR="/usr/local/rx-ui"
APP_BIN="${APP_DIR}/rx-ui"
SERVICE_NAME="rx-ui"

[[ $EUID -ne 0 ]] && echo -e "${red}错误:${plain} 请使用 root 运行" && exit 1

logi(){ echo -e "${green}[INF]${plain} $*"; }
loge(){ echo -e "${red}[ERR]${plain} $*"; }

check_install() {
  [[ -x "$APP_BIN" ]] || { loge "未检测到 ${APP_BIN}，请先安装"; return 1; }
  return 0
}

run_app() {
  (cd "$APP_DIR" && "$APP_BIN" "$@")
}

get_installed_version() {
  [[ -f "${APP_DIR}/VERSION" ]] && cat "${APP_DIR}/VERSION" || echo "unknown"
}

uses_openrc(){
  if [[ -d /run/systemd/system ]] && command -v systemctl >/dev/null; then
    return 1
  fi
  [[ -x "/etc/init.d/$SERVICE_NAME" ]] && command -v rc-service >/dev/null
}

service_action(){
  if uses_openrc; then
    rc-service "$SERVICE_NAME" "$1"
  else
    systemctl "$1" "$SERVICE_NAME" "${@:2}"
  fi
}

start_panel(){ service_action start && logi "已启动"; }
stop_panel(){ service_action stop && logi "已停止"; }
restart_panel(){
  if service_action restart; then
    logi "服务已重启"
  else
    loge "服务重启失败，请用 Rx-ui status 查看状态"
    return 1
  fi
}
status_panel(){ service_action status --no-pager -l; }
logs_panel(){
  if uses_openrc; then
    tail -n 100 /var/log/rx-ui.log
  else
    journalctl -u "$SERVICE_NAME" -e --no-pager -n 100
  fi
}

enable_panel(){
  if uses_openrc; then rc-update add "$SERVICE_NAME" default; else service_action enable; fi
}
disable_panel(){
  if uses_openrc; then rc-update del "$SERVICE_NAME" default; else service_action disable; fi
}

set_port(){
  local port
  read -rp "输入新端口 [1-65535]: " port || return
  [[ -z "$port" ]] && return
  run_app setting -port "$port" && restart_panel
}

reset_admin(){
  local user pass
  read -rp "新用户名 [默认 admin]: " user || return
  read -rsp "新密码 [默认 admin123]: " pass || return
  printf '\n'
  user=${user:-admin}
  pass=${pass:-admin123}
  run_app setting -username "$user" -password "$pass" && restart_panel
}

show_setting(){ run_app setting -show; }

update_panel(){
  read -rp "确认升级到最新版本? [y/N]: " c
  [[ "$c" =~ ^[Yy]$ ]] || return
  local installer
  installer=$(curl -fsSL --retry 2 https://raw.githubusercontent.com/DmLeaves/Rx-ui/main/install.sh) || return
  bash -c "$installer"
}

uninstall_panel(){
  read -rp "确认卸载 Rx-ui? [y/N]: " c
  [[ "$c" =~ ^[Yy]$ ]] || return
  service_action stop 2>/dev/null || true
  disable_panel 2>/dev/null || true
  if uses_openrc; then
    rm -f "/etc/init.d/$SERVICE_NAME" "/etc/conf.d/$SERVICE_NAME"
  else
    rm -f "/etc/systemd/system/$SERVICE_NAME.service" "/etc/systemd/system/$SERVICE_NAME.service.d/20-rx-ui-memory.conf"
    systemctl daemon-reload
  fi
  rm -rf "$APP_DIR"
  rm -f /usr/bin/Rx-ui /usr/bin/rx-ui
  logi "已卸载"
}

show_usage(){
  cat <<EOF
Rx-ui 管理命令 (script: ${SCRIPT_VERSION}, installed: $(get_installed_version)):
  Rx-ui                打开交互菜单
  Rx-ui start          启动
  Rx-ui stop           停止
  Rx-ui restart        重启
  Rx-ui status         状态
  Rx-ui log            日志
  Rx-ui enable         开机自启
  Rx-ui disable        取消开机自启
  Rx-ui setting        查看设置
  Rx-ui set-port       修改面板端口
  Rx-ui reset-admin    重置管理员账号密码
  Rx-ui update         升级
  Rx-ui uninstall      卸载
EOF
}

show_menu(){
  while true; do
    echo -e "\n${green}Rx-ui 管理菜单${plain} (script: ${SCRIPT_VERSION} | installed: $(get_installed_version))"
    echo " 0. 退出"
    echo " 1. 启动"
    echo " 2. 停止"
    echo " 3. 重启"
    echo " 4. 状态"
    echo " 5. 日志"
    echo " 6. 开机自启"
    echo " 7. 取消开机自启"
    echo " 8. 修改面板端口"
    echo " 9. 重置管理员账号/密码"
    echo "10. 查看当前设置"
    echo "11. 升级"
    echo "12. 卸载"
    read -rp "请选择 [0-12]: " n
    case "$n" in
      0) exit 0 ;;
      1) check_install && start_panel ;;
      2) check_install && stop_panel ;;
      3) check_install && restart_panel ;;
      4) check_install && status_panel ;;
      5) check_install && logs_panel ;;
      6) check_install && enable_panel ;;
      7) check_install && disable_panel ;;
      8) check_install && set_port ;;
      9) check_install && reset_admin ;;
      10) check_install && show_setting ;;
      11) update_panel ; exit $? ;;
      12) uninstall_panel ; exit 0 ;;
      *) loge "请输入 0-12" ;;
    esac
  done
}

case "${1:-}" in
  "") show_menu ;;
  start) check_install && start_panel ;;
  stop) check_install && stop_panel ;;
  restart) check_install && restart_panel ;;
  status) check_install && status_panel ;;
  log) check_install && logs_panel ;;
  enable) check_install && enable_panel ;;
  disable) check_install && disable_panel ;;
  setting) check_install && show_setting ;;
  set-port) check_install && set_port ;;
  reset-admin) check_install && reset_admin ;;
  update) update_panel ;;
  uninstall) uninstall_panel ;;
  *) show_usage ;;
esac
