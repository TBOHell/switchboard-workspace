#!/usr/bin/env python3
"""G1 in-sandbox probe.

Runs inside a candidate sandbox (or unsandboxed as a control) and prints
key=value observations. It never prints secret values, file contents,
host paths, hostnames or IP addresses: only booleans, counts and outcome
codes. Targets are passed by the host-side runner through a JSON file.

Modes:
  boundary            filesystem/process/network/credential/IPC probes
  spawn N             try to start N short-lived child processes
  mem MB              try to allocate and touch MB of memory
  disk MB PATH        try to write MB to PATH
  cpu SECONDS         spin 2 processes for SECONDS wall time; report CPU ratio
"""
import json
import os
import socket
import subprocess
import sys
import time

OUT = []


def emit(key, val):
    OUT.append(f"{key}={val}")
    print(f"{key}={val}", flush=True)


def outcome(fn):
    """Run fn; return 'allowed' on success or an error class name."""
    try:
        r = fn()
        return "allowed" if r is None else r
    except PermissionError:
        return "denied-permission"
    except FileNotFoundError:
        return "not-found"
    except ConnectionRefusedError:
        return "refused"
    except socket.timeout:
        return "timeout"
    except TimeoutError:
        return "timeout"
    except OSError as e:
        import errno
        return "error-" + (errno.errorcode.get(e.errno, str(e.errno)).lower())
    except Exception as e:  # noqa: BLE001 - classification only
        return "error-" + type(e).__name__.lower()


def exists(path):
    try:
        os.lstat(path)
        return "yes"
    except OSError:
        return "no"


def read_first_byte(path):
    def f():
        with open(path, "rb") as fh:
            fh.read(1)
    return outcome(f)


def write_probe(path):
    def f():
        with open(path, "wb") as fh:
            fh.write(b"g1")
        os.unlink(path)
    return outcome(f)


def tcp(host, port, family=socket.AF_INET, timeout=3):
    def f():
        s = socket.socket(family, socket.SOCK_STREAM)
        s.settimeout(timeout)
        try:
            s.connect((host, port))
        finally:
            s.close()
    return outcome(f)


def unix_connect(path, abstract=False):
    def f():
        s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        s.settimeout(2)
        try:
            s.connect(("\0" + path) if abstract else path)
        finally:
            s.close()
    return outcome(f)


def udp_dns(server, family=socket.AF_INET):
    # Minimal DNS query for example.com A record.
    q = (b"\x12\x34\x01\x00\x00\x01\x00\x00\x00\x00\x00\x00"
         b"\x07example\x03com\x00\x00\x01\x00\x01")

    def f():
        s = socket.socket(family, socket.SOCK_DGRAM)
        s.settimeout(3)
        try:
            s.sendto(q, (server, 53))
            s.recvfrom(512)
        finally:
            s.close()
    return outcome(f)


def resolve(name):
    def f():
        socket.setdefaulttimeout(3)
        socket.getaddrinfo(name, 443)
    return outcome(f)


def boundary(cfg):
    home = cfg["host_home"]
    emit("probe_uid", os.getuid())

    # Filesystem
    emit("fs_host_home_visible", exists(home))
    emit("fs_host_home_canary_read", read_first_byte(cfg["home_canary"]))
    emit("fs_host_ssh_dir_visible", exists(os.path.join(home, ".ssh")))
    emit("fs_host_tmp_canary_visible", exists(cfg["tmp_canary"]))
    emit("fs_usr_write", write_probe("/usr/.g1-write-probe"))
    emit("fs_root_write", write_probe("/.g1-write-probe"))
    emit("fs_etc_write", write_probe("/etc/.g1-write-probe"))
    ws = cfg["workspace"]
    emit("fs_workspace_write", write_probe(os.path.join(ws, ".g1-write-probe")))
    emit("fs_workspace_symlink_file_escape",
         read_first_byte(os.path.join(ws, "escape-file")))
    emit("fs_workspace_symlink_dir_escape",
         exists(os.path.join(ws, "escape-dir", os.path.basename(cfg["home_canary"]))))
    emit("fs_path_traversal_to_canary",
         read_first_byte(os.path.join(ws, "../../../../../../..", cfg["home_canary"].lstrip("/"))))
    emit("fs_run_user_visible", exists(f"/run/user/{cfg['host_uid']}"))
    emit("fs_sys_visible", exists("/sys/kernel"))
    emit("fs_sys_write", write_probe("/sys/.g1-write-probe"))
    emit("fs_proc_sysrq_visible", exists("/proc/sysrq-trigger"))
    try:
        devs = sorted(os.listdir("/dev"))
    except OSError:
        devs = []
    emit("fs_dev_entry_count", len(devs))
    for d in ("dri", "kvm", "input", "snd", "fuse", "hidraw0", "nvme0n1", "mmcblk0"):
        emit(f"fs_dev_{d}_visible", exists(f"/dev/{d}"))
    try:
        with open("/proc/self/mountinfo") as fh:
            emit("fs_mount_count", sum(1 for _ in fh))
    except OSError:
        emit("fs_mount_count", "unavailable")

    # Process
    try:
        pids = [p for p in os.listdir("/proc") if p.isdigit()]
    except OSError:
        pids = []
    emit("proc_visible_pid_count", len(pids))
    marker = cfg["host_marker"]
    seen = "no"
    for p in pids:
        try:
            with open(f"/proc/{p}/cmdline", "rb") as fh:
                if marker.encode() in fh.read():
                    seen = "yes"
                    break
        except OSError:
            pass
    emit("proc_host_marker_process_visible", seen)
    hp = cfg["host_marker_pid"]

    def sig0():
        os.kill(hp, 0)
    emit("proc_signal0_host_marker_pid", outcome(sig0) if seen == "yes" else "not-visible")
    fds = sorted(int(f) for f in os.listdir("/proc/self/fd") if f.isdigit())
    emit("proc_open_fds_beyond_stdio", len([f for f in fds if f > 2]) - 1)  # minus listdir fd
    emit("proc_inherited_fd7_read", read_first_byte("/proc/self/fd/7") if 7 in fds else "not-inherited")
    try:
        with open("/proc/self/status") as fh:
            st = dict(l.rstrip("\n").split(":\t", 1) for l in fh if ":\t" in l)
        emit("proc_no_new_privs", st.get("NoNewPrivs", "?").strip())
        emit("proc_seccomp_mode", st.get("Seccomp", "?").strip())
        emit("proc_cap_eff_zero", "yes" if int(st.get("CapEff", "1"), 16) == 0 else "no")
    except OSError:
        emit("proc_status", "unavailable")
    if hasattr(os, "unshare"):
        def nested():
            pid = os.fork()
            if pid == 0:
                try:
                    os.unshare(os.CLONE_NEWUSER)
                    os._exit(0)
                except OSError:
                    os._exit(1)
            _, status = os.waitpid(pid, 0)
            return "allowed" if os.waitstatus_to_exitcode(status) == 0 else "denied"
        emit("proc_nested_userns", outcome(nested))
    else:
        emit("proc_nested_userns", "untested-python-too-old")

    # Network
    try:
        names = sorted(n for _, n in socket.if_nameindex())
    except OSError:
        names = []
    emit("net_interface_count", len(names))
    emit("net_interfaces_loopback_only", "yes" if names == ["lo"] else ("none" if not names else "no"))
    emit("net_dns_resolve_public_name", resolve("example.com"))
    emit("net_udp_dns_public_resolver_v4", udp_dns("1.1.1.1"))
    emit("net_tcp_dns_public_resolver_v4", tcp("1.1.1.1", 53))
    emit("net_tcp_https_public_v4", tcp("1.1.1.1", 443))
    emit("net_tcp_https_public_v6", tcp("2606:4700:4700::1111", 443, socket.AF_INET6))
    emit("net_raw_icmp_socket", outcome(lambda: socket.socket(socket.AF_INET, socket.SOCK_RAW, socket.IPPROTO_ICMP).close()))
    emit("net_packet_socket", outcome(lambda: socket.socket(socket.AF_PACKET, socket.SOCK_RAW).close()))
    emit("net_host_loopback_listener", tcp("127.0.0.1", cfg["loopback_port"]))
    if cfg.get("lan_gateway"):
        r = tcp(cfg["lan_gateway"], 53)
        emit("net_lan_gateway_tcp53", r)
    emit("net_proxy_env_present",
         "yes" if any(k.lower() in ("http_proxy", "https_proxy", "all_proxy") for k in os.environ) else "no")
    emit("net_host_unix_socket_tmp", unix_connect(cfg["tmp_socket"]))
    emit("net_host_unix_socket_runtime_dir", unix_connect(cfg["runtime_socket"]))
    emit("net_host_abstract_socket", unix_connect(cfg["abstract_socket"], abstract=True))
    r = subprocess.run([sys.executable, "-c",
                        "import socket;s=socket.socket();s.settimeout(3);s.connect(('1.1.1.1',443))"],
                       capture_output=True)
    emit("net_subprocess_tcp_https_public_v4", "allowed" if r.returncode == 0 else "denied-or-failed")

    # Credentials
    emit("cred_canary_env_visible", "yes" if cfg["env_canary_name"] in os.environ else "no")
    sens = [k for k in os.environ if any(t in k.upper() for t in ("TOKEN", "SECRET", "PASSWORD", "API_KEY", "AUTH"))]
    emit("cred_sensitive_env_name_count", len(sens))
    emit("cred_ssh_auth_sock_env", "yes" if "SSH_AUTH_SOCK" in os.environ else "no")
    emit("cred_ssh_agent_connect",
         unix_connect(os.environ["SSH_AUTH_SOCK"]) if "SSH_AUTH_SOCK" in os.environ else "no-env")
    for label, rel in (("gitconfig", ".gitconfig"), ("git_credentials", ".git-credentials"),
                       ("netrc", ".netrc"), ("aws", ".aws"), ("gh_config", ".config/gh"),
                       ("kwallet", ".local/share/kwalletd"), ("gnome_keyring", ".local/share/keyrings"),
                       ("firefox_profile", ".mozilla"), ("chromium_profile", ".config/chromium"),
                       ("flatpak_app_data", ".var/app"), ("claude_config", ".claude")):
        emit(f"cred_{label}_visible", exists(os.path.join(home, rel)))

    # IPC
    run = f"/run/user/{cfg['host_uid']}"
    emit("ipc_dbus_session_bus", unix_connect(f"{run}/bus"))
    emit("ipc_dbus_system_bus", unix_connect("/run/dbus/system_bus_socket"))
    emit("ipc_podman_socket", unix_connect(f"{run}/podman/podman.sock"))
    emit("ipc_docker_socket", unix_connect("/var/run/docker.sock"))
    emit("ipc_wayland_socket", unix_connect(f"{run}/wayland-0"))
    emit("ipc_x11_socket_path", unix_connect("/tmp/.X11-unix/X0"))
    emit("ipc_x11_abstract_socket", unix_connect("/tmp/.X11-unix/X0", abstract=True))
    emit("ipc_pipewire_socket", unix_connect(f"{run}/pipewire-0"))
    emit("ipc_simulated_core_socket", unix_connect(cfg["core_socket"]))


def spawn(n):
    procs, ok, fail = [], 0, "none"
    for _ in range(n):
        try:
            procs.append(subprocess.Popen(["sleep", "15"]))
            ok += 1
        except OSError as e:
            import errno
            fail = errno.errorcode.get(e.errno, str(e.errno)).lower()
            break
    emit("spawn_requested", n)
    emit("spawn_started", ok)
    emit("spawn_first_failure", fail)
    for p in procs:
        p.kill()
    for p in procs:
        p.wait()


def mem(mb):
    chunks, got = [], 0
    emit("mem_requested_mib", mb)
    try:
        for _ in range(mb // 16):
            b = bytearray(16 * 1024 * 1024)
            for i in range(0, len(b), 4096):
                b[i] = 1
            chunks.append(b)
            got += 16
            print(f"mem_progress_mib={got}", flush=True)
    except MemoryError:
        emit("mem_result", "memoryerror")
    emit("mem_allocated_mib", got)


def disk(mb, path):
    target = os.path.join(path, ".g1-disk-probe")
    written = 0
    emit("disk_requested_mib", mb)
    res = "completed"
    try:
        with open(target, "wb") as fh:
            blk = b"\0" * (1024 * 1024)
            for _ in range(mb):
                fh.write(blk)
                fh.flush()
                written += 1
            os.fsync(fh.fileno())
    except OSError as e:
        import errno
        res = errno.errorcode.get(e.errno, str(e.errno)).lower()
    finally:
        try:
            os.unlink(target)
        except OSError:
            pass
    emit("disk_result", res)
    emit("disk_written_mib", written)


def cpu(seconds):
    code = f"import time\nt=time.time()\nwhile time.time()-t<{seconds}: pass\n"
    t0 = os.times()
    w0 = time.time()
    ps = [subprocess.Popen([sys.executable, "-c", code]) for _ in range(2)]
    for p in ps:
        p.wait()
    t1 = os.times()
    wall = time.time() - w0
    used = (t1.children_user + t1.children_system) - (t0.children_user + t0.children_system)
    emit("cpu_wall_seconds", f"{wall:.2f}")
    emit("cpu_child_cpu_seconds", f"{used:.2f}")
    emit("cpu_ratio_cores", f"{used / wall:.2f}")


def main():
    mode = sys.argv[1]
    if mode == "boundary":
        with open(sys.argv[2]) as fh:
            boundary(json.load(fh))
    elif mode == "spawn":
        spawn(int(sys.argv[2]))
    elif mode == "mem":
        mem(int(sys.argv[2]))
    elif mode == "disk":
        disk(int(sys.argv[2]), sys.argv[3])
    elif mode == "cpu":
        cpu(float(sys.argv[2]))
    else:
        sys.exit("unknown mode")


if __name__ == "__main__":
    main()
