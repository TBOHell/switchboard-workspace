#!/usr/bin/env bash
set -u
export LC_ALL=C

section() {
  printf '\n[%s]\n' "$1"
}

value() {
  local label="$1" val="${2:-}"
  if [[ -n "$val" ]]; then
    printf '%s=%s\n' "$label" "$val"
  else
    printf '%s=unavailable\n' "$label"
  fi
}

read_value() {
  local label="$1" path="$2" val
  if [[ -r "$path" ]]; then
    val="$(head -n 1 -- "$path" 2>/dev/null | tr -d '\r')"
    value "$label" "$val"
  else
    value "$label" "unavailable"
  fi
}

command_version() {
  local label="$1" command_name="$2" output
  if command -v "$command_name" >/dev/null 2>&1; then
    case "$command_name" in
      podman|bwrap|flatpak|systemd-run)
        output="$("$command_name" --version 2>&1 | head -n 1)" || output="version-command-failed"
        ;;
      snap)
        output="$(snap version 2>&1 | head -n 1)" || output="version-command-failed"
        ;;
      *) output="installed" ;;
    esac
    value "$label" "$output"
  else
    value "$label" "not-installed"
  fi
}

section "Capture"
value "captured_utc" "$(date -u '+%Y-%m-%dT%H:%M:%SZ' 2>/dev/null || printf unavailable)"
value "effective_uid" "$(id -u 2>/dev/null || printf unavailable)"
value "shell" "${BASH_VERSION:-unknown}"

section "Operating system and kernel"
if [[ -r /etc/os-release ]]; then
  while IFS='=' read -r key val; do
    case "$key" in
      ID|VERSION_ID|PRETTY_NAME)
        val="${val%\"}"
        val="${val#\"}"
        value "os_${key,,}" "$val"
        ;;
    esac
  done < /etc/os-release
else
  value "os_release" "unavailable"
fi
value "kernel" "$(uname -sr 2>/dev/null || printf unavailable)"
value "architecture" "$(uname -m 2>/dev/null || printf unavailable)"
value "init_process" "$(ps -p 1 -o comm= 2>/dev/null | head -n 1 || printf unavailable)"

section "CPU and memory"
value "logical_cpu_count" "$(getconf _NPROCESSORS_ONLN 2>/dev/null || printf unavailable)"
if command -v lscpu >/dev/null 2>&1; then
  cpu_model="$(lscpu 2>/dev/null | awk -F: '/^Model name:/ {sub(/^[ \t]+/, "", $2); print $2; exit}')"
else
  cpu_model="$(awk -F: '/^model name[ \t]*:/ {sub(/^[ \t]+/, "", $2); print $2; exit}' /proc/cpuinfo 2>/dev/null)"
fi
value "cpu_model" "$cpu_model"
value "memory_total_kib" "$(awk '/^MemTotal:/ {print $2; exit}' /proc/meminfo 2>/dev/null)"

section "Filesystem and storage"
report_fs() {
  local label="$1" target="$2" fs_type fs_flags available
  if [[ -d "$target" ]] && command -v findmnt >/dev/null 2>&1; then
    fs_type="$(findmnt -n -o FSTYPE --target "$target" 2>/dev/null | head -n 1)"
    fs_flags="$(findmnt -n -o OPTIONS --target "$target" 2>/dev/null | head -n 1 | awk -F, '{for (i = 1; i <= NF; i++) if ($i ~ /^(ro|rw|nosuid|nodev|noexec|relatime|strictatime|lazytime|sync|dirsync)$/) {printf "%s%s", sep, $i; sep = ","}}')"
    value "${label}_mount" "${fs_type}${fs_flags:+ $fs_flags}"
  else
    value "${label}_mount" "unavailable"
  fi
  if [[ -d "$target" ]] && command -v df >/dev/null 2>&1; then
    available="$(df -Pk -- "$target" 2>/dev/null | awk 'NR == 2 {print $4}')"
    value "${label}_available_kib" "$available"
  else
    value "${label}_available_kib" "unavailable"
  fi
}
report_fs "home" "${HOME:-/}"
if [[ -n "${SWITCHBOARD_HOME:-}" ]]; then
  if [[ -d "$SWITCHBOARD_HOME" ]]; then
    report_fs "switchboard_home" "$SWITCHBOARD_HOME"
  else
    value "switchboard_home_mount" "configured_but_not_present"
  fi
else
  value "switchboard_home_mount" "not_configured_in_environment"
fi

section "Namespaces, cgroups and kernel controls"
if command -v unshare >/dev/null 2>&1; then value "unshare_tool" "installed"; else value "unshare_tool" "not-installed"; fi
if [[ -e /proc/self/ns/user ]]; then value "user_namespace_visible" "yes"; else value "user_namespace_visible" "no"; fi
if [[ -e /proc/self/ns/net ]]; then value "network_namespace_visible" "yes"; else value "network_namespace_visible" "no"; fi
read_value "max_user_namespaces" /proc/sys/user/max_user_namespaces
read_value "unprivileged_userns_clone" /proc/sys/kernel/unprivileged_userns_clone
read_value "seccomp_actions" /proc/sys/kernel/seccomp/actions_avail
if [[ -r /sys/fs/cgroup/cgroup.controllers ]]; then
  value "cgroup_filesystem" "$(stat -fc '%T' /sys/fs/cgroup 2>/dev/null || printf unknown)"
  value "cgroup_v2_controllers" "$(tr '\n' ' ' < /sys/fs/cgroup/cgroup.controllers)"
else
  value "cgroup_v2_controllers" "unavailable_or_not_v2"
fi
read_value "enabled_lsm" /sys/kernel/security/lsm

section "User session and system services"
value "session_type" "${XDG_SESSION_TYPE:-unset}"
value "desktop_environment" "${XDG_CURRENT_DESKTOP:-unset}"
if [[ -n "${XDG_RUNTIME_DIR:-}" && -S "${XDG_RUNTIME_DIR}/bus" ]]; then
  value "user_systemd_bus" "present"
else
  value "user_systemd_bus" "not_observed"
fi
command_version "systemd_run" systemd-run

section "Sandbox and packaging tools"
command_version "podman" podman
command_version "bubblewrap" bwrap
command_version "flatpak" flatpak
command_version "snap" snap

section "Capture limits"
printf '%s\n' \
  'read_only=yes' \
  'network_access=none' \
  'privilege_escalation=none' \
  'hostnames_ip_addresses_mac_addresses_serials_and_credentials=not_collected' \
  'note=inventory_presence_and_configuration_are_not_enforcement_evidence'
