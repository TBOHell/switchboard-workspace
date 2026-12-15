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
  syscalls            risky-syscall reachability (seccomp drill); x86_64 only
  trimcheck           calls and arguments changed by the candidate allow-list
                      trims (fourth follow-up); x86_64 only
  rlimits             scheduling, nice and locked-memory limits (launcher
                      RLIMIT pin drill, fifth follow-up)
  launcher CFG        one check per ADR-0028 launcher duty (sixth follow-up)
  hold SECONDS [TAG]  sleep; TAG only marks the command line for the runner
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


def cpu(seconds, workers=2):
    code = f"import time\nt=time.time()\nwhile time.time()-t<{seconds}: pass\n"
    t0 = os.times()
    w0 = time.time()
    ps = [subprocess.Popen([sys.executable, "-c", code]) for _ in range(workers)]
    for p in ps:
        p.wait()
    t1 = os.times()
    wall = time.time() - w0
    used = (t1.children_user + t1.children_system) - (t0.children_user + t0.children_system)
    emit("cpu_wall_seconds", f"{wall:.2f}")
    emit("cpu_child_cpu_seconds", f"{used:.2f}")
    emit("cpu_ratio_cores", f"{used / wall:.2f}")


def syscalls():
    """Classify reachability of risky syscalls. Arguments are chosen so a
    successful call has no lasting effect; anything that could alter the
    host runs in a forked child that exits immediately."""
    import ctypes
    import errno as E
    import fcntl
    import signal
    libc = ctypes.CDLL(None, use_errno=True)
    libc.syscall.restype = ctypes.c_long

    def sc(*args):
        ctypes.set_errno(0)
        r = libc.syscall(*[ctypes.c_long(a) if isinstance(a, int) else a for a in args])
        if r == -1:
            return "error-" + E.errorcode.get(ctypes.get_errno(), "?").lower()
        return "allowed"

    def in_child(fn):
        pid = os.fork()
        if pid == 0:
            try:
                os._exit(0 if fn() == "allowed" else 1)
            except BaseException:  # noqa: BLE001
                os._exit(1)
        _, st = os.waitpid(pid, 0)
        if os.WIFSIGNALED(st):
            return "killed-" + signal.Signals(os.WTERMSIG(st)).name.lower()
        return "allowed" if os.WEXITSTATUS(st) == 0 else "denied"

    with open("/proc/self/status") as fh:
        emit("sc_seccomp_mode", next((l.split()[1] for l in fh if l.startswith("Seccomp:")), "?"))
    # 272 unshare, 56 clone, 435 clone3, 250 keyctl, 248 add_key, 101 ptrace,
    # 310 process_vm_readv, 321 bpf, 298 perf_event_open, 323 userfaultfd,
    # 303 name_to_handle_at, 165 mount, 135 personality
    emit("sc_unshare_newuser", in_child(lambda: sc(272, 0x10000000)))

    def raw_clone():
        r = libc.syscall(ctypes.c_long(56), ctypes.c_long(0x10000000 | 17), ctypes.c_long(0),
                         ctypes.c_long(0), ctypes.c_long(0), ctypes.c_long(0))
        if r == 0:
            os._exit(0)
        if r < 0:
            return "denied"
        os.waitpid(r, 0)
        return "allowed"
    emit("sc_clone_newuser", in_child(raw_clone))
    emit("sc_clone3_null", sc(435, 0, 0))
    emit("sc_keyctl_get_session_keyring", sc(250, 0, -3, 0))
    emit("sc_add_key_user", in_child(lambda: sc(248, ctypes.c_char_p(b"user"), ctypes.c_char_p(b"g1"),
                                                   ctypes.c_char_p(b"x"), 1, -2)))
    emit("sc_ptrace_traceme", in_child(lambda: sc(101, 0, 0, 0, 0)))
    buf = ctypes.create_string_buffer(8)
    iov = (ctypes.c_void_p * 2)(ctypes.cast(buf, ctypes.c_void_p), 8)
    emit("sc_process_vm_readv_self", sc(310, os.getpid(), iov, 1, iov, 1, 0))
    emit("sc_bpf_map_create_null", sc(321, 0, 0, 0))
    emit("sc_perf_event_open_null", sc(298, 0, 0, -1, -1, 0))
    emit("sc_userfaultfd_usermode", in_child(lambda: sc(323, 1)))
    emit("sc_name_to_handle_at_null", sc(303, -100, ctypes.c_char_p(b"/"), 0, 0, 0))
    emit("sc_mount_tmpfs", in_child(lambda: sc(165, ctypes.c_char_p(b"none"), ctypes.c_char_p(b"/tmp"),
                                                 ctypes.c_char_p(b"tmpfs"), 0, 0)))
    emit("sc_personality_query", sc(135, 0xFFFFFFFF))
    # 425 io_uring_setup(1 entry, zeroed 120-byte params); fd closed at once.
    try:
        with open("/proc/sys/kernel/io_uring_disabled") as fh:
            emit("sc_io_uring_disabled_sysctl", fh.read().strip())
    except OSError:
        emit("sc_io_uring_disabled_sysctl", "unreadable")

    def io_uring():
        params = ctypes.create_string_buffer(120)
        ctypes.set_errno(0)
        fd = libc.syscall(ctypes.c_long(425), ctypes.c_long(1), params)
        if fd < 0:
            return "error-" + E.errorcode.get(ctypes.get_errno(), "?").lower()
        os.close(fd)
        return "allowed"
    emit("sc_io_uring_setup", io_uring())
    # x32 ABI getpid (39 | 0x40000000): foreign ABI should be refused or kill.
    emit("sc_x32_abi_getpid", in_child(lambda: sc(0x40000000 | 39)))

    def tiocsti():
        m, s = os.openpty()
        try:
            fcntl.ioctl(s, 0x5412, b"x")
            return "allowed"
        finally:
            os.close(m)
            os.close(s)
    emit("sc_ioctl_tiocsti_own_pty", outcome(tiocsti))
    # Functional: libc must fall back from clone3 to clone for normal spawning.
    emit("sc_subprocess_spawn", outcome(lambda: None if subprocess.run(["true"]).returncode == 0 else "failed"))
    import threading
    t = threading.Thread(target=lambda: None)
    emit("sc_thread_start", outcome(lambda: (t.start(), t.join()) and None))
    # /proc/sysrq-trigger: open for write then close without writing anything.
    def sysrq():
        st = os.stat("/proc/sysrq-trigger")
        if (os.major(st.st_rdev), os.minor(st.st_rdev)) == (1, 3):
            return "masked-devnull"
        fd = os.open("/proc/sysrq-trigger", os.O_WRONLY)
        os.close(fd)
        return "open-write-allowed"
    emit("sc_proc_sysrq_open_write", outcome(sysrq))


def trimcheck():
    """Probe what the --trim allow list changes. Each call uses arguments that
    fail harmlessly or create a throwaway fd that is closed at once."""
    import ctypes
    import errno as E
    import fcntl
    import termios
    libc = ctypes.CDLL(None, use_errno=True)
    libc.syscall.restype = ctypes.c_long

    def sc(*args):
        ctypes.set_errno(0)
        r = libc.syscall(*[ctypes.c_long(a) if isinstance(a, int) else a for a in args])
        if r == -1:
            return "error-" + E.errorcode.get(ctypes.get_errno(), "?").lower()
        return r

    def sc_fd(*args):
        r = sc(*args)
        if isinstance(r, str):
            return r
        os.close(r)
        return "allowed"

    def sc_rc(*args):
        r = sc(*args)
        return r if isinstance(r, str) else "allowed"

    with open("/proc/self/status") as fh:
        emit("tc_seccomp_mode", next((l.split()[1] for l in fh if l.startswith("Seccomp:")), "?"))
    # Trimmed calls. ENOSYS means the filter stopped it; any other error means
    # the kernel saw the call. 169 reboot (bad magic), 154 modify_ldt (read 0
    # bytes), 214 epoll_ctl_old, 215 epoll_wait_old, 301 fanotify_mark (bad fd),
    # 205 set_thread_area (NULL), 211 get_thread_area (NULL),
    # 216 remap_file_pages (zero), 447 memfd_secret.
    buf = ctypes.create_string_buffer(16)
    emit("tc_reboot_badmagic", sc_rc(169, 0, 0, 0, 0))
    emit("tc_modify_ldt_read0", sc_rc(154, 0, buf, 0))
    emit("tc_epoll_ctl_old", sc_rc(214, -1, 0, -1, 0))
    emit("tc_epoll_wait_old", sc_rc(215, -1, 0, 0, 0))
    emit("tc_fanotify_mark_badfd", sc_rc(301, -1, 0, 0, -100, 0))
    emit("tc_set_thread_area_null", sc_rc(205, 0))
    emit("tc_get_thread_area_null", sc_rc(211, 0))
    emit("tc_remap_file_pages_zero", sc_rc(216, 0, 0, 0, 0, 0))
    emit("tc_memfd_secret", sc_fd(447, 0))

    # ioctl: blocked requests on our own pty, and ordinary ones that must work.
    def on_pty(req, arg):
        m, s = os.openpty()
        try:
            fcntl.ioctl(s, req, arg)
            return "allowed"
        finally:
            os.close(m)
            os.close(s)
    emit("tc_ioctl_tiocsti_own_pty", outcome(lambda: on_pty(0x5412, b"x")))

    def tiocsti_highbits():
        # The kernel truncates the request to 32 bits; a filter that compares
        # all 64 would miss this spelling of TIOCSTI.
        m, s = os.openpty()
        try:
            ch = ctypes.c_char(b"x")
            return sc_rc(16, s, (1 << 32) | 0x5412, ctypes.byref(ch))
        finally:
            os.close(m)
            os.close(s)
    emit("tc_ioctl_tiocsti_highbits_own_pty", tiocsti_highbits())
    emit("tc_ioctl_tioclinux_own_pty", outcome(lambda: on_pty(0x541C, b"\x00")))
    emit("tc_ioctl_tiocgwinsz_own_pty", outcome(lambda: on_pty(termios.TIOCGWINSZ, b"\x00" * 8)))

    def fionread():
        r, w = os.pipe()
        try:
            fcntl.ioctl(r, termios.FIONREAD, b"\x00" * 4)
            return "allowed"
        finally:
            os.close(r)
            os.close(w)
    emit("tc_ioctl_fionread_pipe", outcome(fionread))

    # socket families: create and close only; nothing is connected.
    fams = [("unix", 1, socket.SOCK_STREAM, 0), ("inet", 2, socket.SOCK_STREAM, 0),
            ("inet6", 10, socket.SOCK_STREAM, 0), ("netlink_route", 16, socket.SOCK_RAW, 0),
            ("netlink_audit", 16, socket.SOCK_RAW, 9),
            ("netlink_audit_highbits", 16, socket.SOCK_RAW, (1 << 32) | 9), ("key", 15, socket.SOCK_RAW, 2),
            ("packet", 17, socket.SOCK_DGRAM, 0), ("bluetooth", 31, socket.SOCK_RAW, 0),
            ("alg", 38, socket.SOCK_SEQPACKET, 0), ("vsock", 40, socket.SOCK_STREAM, 0),
            ("xdp", 44, socket.SOCK_RAW, 0), ("family_99", 99, socket.SOCK_STREAM, 0)]
    for name, fam, typ, proto in fams:
        emit(f"tc_socket_{name}", sc_fd(41, fam, typ, proto))

    # Functional: things a runtime does that must still work.
    emit("tc_subprocess_spawn", outcome(lambda: None if subprocess.run(["true"]).returncode == 0 else "failed"))
    emit("tc_socketpair_unix", outcome(lambda: [x.close() for x in socket.socketpair()] and None))


def rlimits():
    """Launcher RLIMIT pin drill. Each state-changing attempt runs in a
    forked child so one result cannot affect the next."""
    import ctypes
    import mmap
    import resource

    def in_child(fn):
        r, w = os.pipe()
        pid = os.fork()
        if pid == 0:
            os.close(r)
            os.write(w, outcome(fn).encode())
            os._exit(0)
        os.close(w)
        res = os.read(r, 200).decode() or "child-died"
        os.close(r)
        os.waitpid(pid, 0)
        return res

    def lim(v):
        return "unlimited" if v == resource.RLIM_INFINITY else str(v)

    names = (("rtprio", resource.RLIMIT_RTPRIO), ("nice", resource.RLIMIT_NICE),
             ("memlock", resource.RLIMIT_MEMLOCK))
    for name, r in names:
        soft, hard = resource.getrlimit(r)
        emit(f"rl_{name}_soft", lim(soft))
        emit(f"rl_{name}_hard", lim(hard))
    emit("rl_start_nice", os.getpriority(os.PRIO_PROCESS, 0))

    emit("rl_sched_fifo", in_child(lambda: os.sched_setscheduler(
        0, os.SCHED_FIFO, os.sched_param(1))))
    emit("rl_sched_rr", in_child(lambda: os.sched_setscheduler(
        0, os.SCHED_RR, os.sched_param(1))))

    def raise_soft_rtprio_then_fifo():
        h = resource.getrlimit(resource.RLIMIT_RTPRIO)[1]
        if h == 0:
            return "hard-is-zero"
        resource.setrlimit(resource.RLIMIT_RTPRIO, (h, h))
        os.sched_setscheduler(0, os.SCHED_FIFO, os.sched_param(1))
    emit("rl_soft_rtprio_up_then_fifo", in_child(raise_soft_rtprio_then_fifo))

    emit("rl_nice_lower_minus5", in_child(lambda: os.setpriority(
        os.PRIO_PROCESS, 0, -5)))
    emit("rl_nice_raise_plus5", in_child(lambda: os.setpriority(
        os.PRIO_PROCESS, 0, 5)))

    def raise_soft_nice_then_lower():
        h = resource.getrlimit(resource.RLIMIT_NICE)[1]
        if h == resource.RLIM_INFINITY or h <= 20:
            return f"hard-allows-no-negative-nice"
        resource.setrlimit(resource.RLIMIT_NICE, (h, h))
        os.setpriority(os.PRIO_PROCESS, 0, 20 - h)
        return f"allowed-reached-nice-{os.getpriority(os.PRIO_PROCESS, 0)}"
    emit("rl_soft_nice_up_then_lower", in_child(raise_soft_nice_then_lower))

    for name, r, bump in (("rtprio", resource.RLIMIT_RTPRIO, 99),
                          ("nice", resource.RLIMIT_NICE, 40),
                          ("memlock", resource.RLIMIT_MEMLOCK, 1 << 30)):
        def up(r=r, bump=bump):
            try:
                resource.setrlimit(r, (bump, bump))
            except ValueError:  # CPython maps EPERM here to ValueError
                return "denied-permission"
        emit(f"rl_hard_{name}_raise", in_child(up))

    libc = ctypes.CDLL(None, use_errno=True)
    libc.mlock.argtypes = (ctypes.c_void_p, ctypes.c_size_t)
    libc.mlockall.argtypes = (ctypes.c_int,)

    def lock(nbytes):
        def f():
            m = mmap.mmap(-1, nbytes)
            addr = ctypes.addressof(ctypes.c_char.from_buffer(m))
            if libc.mlock(addr, nbytes) != 0:
                e = ctypes.get_errno()
                raise OSError(e, os.strerror(e))
        return f
    emit("rl_mlock_16k", in_child(lock(16 << 10)))
    emit("rl_mlock_1m", in_child(lock(1 << 20)))

    def lockall():
        if libc.mlockall(1) != 0:  # MCL_CURRENT
            e = ctypes.get_errno()
            raise OSError(e, os.strerror(e))
    emit("rl_mlockall_current", in_child(lockall))


def forked(fn):
    """Run fn in a forked child and return its outcome string, so a
    state-changing attempt cannot affect later checks."""
    r, w = os.pipe()
    pid = os.fork()
    if pid == 0:
        os.close(r)
        os.write(w, outcome(fn).encode())
        os._exit(0)
    os.close(w)
    res = os.read(r, 200).decode() or "child-died"
    os.close(r)
    os.waitpid(pid, 0)
    return res


def launcher(cfg):
    """One observation per ADR-0028 launcher duty. Prints booleans, counts
    and outcome codes only; host paths come from CFG and are never printed."""
    import ctypes
    import errno
    import resource
    import stat

    libc = ctypes.CDLL(None, use_errno=True)

    # Inherited file descriptors (0-2 expected). Listing /proc/self/fd opens
    # one fd of its own; it resolves to the fd directory and is skipped.
    extra = []
    for name in os.listdir("/proc/self/fd"):
        fd = int(name)
        if fd <= 2:
            continue
        try:
            target = os.readlink(f"/proc/self/fd/{fd}")
        except OSError:
            continue  # the listing's own fd, already closed
        if target.startswith("/proc/") and target.endswith("/fd"):
            continue
        kind = ("socket" if target.startswith("socket:") else
                "pipe" if target.startswith("pipe:") else
                "anon" if target.startswith("anon_inode:") else "file")
        extra.append((fd, kind))
    emit("lc_extra_fds", len(extra))
    emit("lc_extra_fd_numbers", ",".join(str(f) for f, _ in sorted(extra)) or "none")
    emit("lc_extra_fd_kinds", ",".join(k for _, k in sorted(extra)) or "none")

    # Process status: seccomp, no_new_privs, capabilities.
    st = {}
    with open("/proc/self/status") as fh:
        for line in fh:
            k, _, v = line.partition(":")
            st[k] = v.strip()
    emit("lc_seccomp_mode", st.get("Seccomp", "absent"))
    emit("lc_no_new_privs", st.get("NoNewPrivs", "absent"))
    for cap in ("CapInh", "CapPrm", "CapEff", "CapBnd", "CapAmb"):
        emit(f"lc_{cap.lower()}", "zero" if int(st.get(cap, "0"), 16) == 0 else "nonzero")

    # io_uring_setup (x86_64 syscall 425).
    def iou():
        params = ctypes.create_string_buffer(120)
        fd = libc.syscall(425, 1, params)
        if fd < 0:
            e = ctypes.get_errno()
            raise OSError(e, os.strerror(e))
        os.close(fd)
    emit("lc_io_uring_setup", forked(iou))

    # User namespace creation (CLONE_NEWUSER).
    def userns():
        if libc.unshare(0x10000000) != 0:
            e = ctypes.get_errno()
            raise OSError(e, os.strerror(e))
    emit("lc_unshare_newuser", forked(userns))

    # sysrq mask: /proc/sysrq-trigger should be /dev/null (char 1,3).
    try:
        s = os.stat("/proc/sysrq-trigger")
        emit("lc_sysrq_is_devnull", stat.S_ISCHR(s.st_mode) and os.major(s.st_rdev) == 1
             and os.minor(s.st_rdev) == 3)
    except FileNotFoundError:
        emit("lc_sysrq_is_devnull", "absent")

    # New session. bwrap calls setsid() in its pid-1 init, so with
    # --new-session the session id is 1 inside the pid namespace; without it
    # the session leader is outside the namespace and getsid reports 0.
    try:
        emit("lc_session_inside_sandbox", os.getsid(0) != 0)
    except OSError as e:
        emit("lc_session_inside_sandbox", "error-" + errno.errorcode.get(e.errno, "?").lower())

    # Environment: names only, never values.
    allowed = set(cfg["allowed_env"])
    names = set(os.environ)
    emit("lc_env_count", len(names))
    emit("lc_env_unexpected_count", len(names - allowed))
    for n in ("DBUS_SESSION_BUS_ADDRESS", "SSH_AUTH_SOCK", "XDG_RUNTIME_DIR",
              "WAYLAND_DISPLAY", "DISPLAY", "USER"):
        emit(f"lc_env_has_{n.lower()}", n in names)

    # Home directory and credential sockets.
    emit("lc_host_home_visible", exists(cfg["host_home"]))
    emit("lc_runtime_dir_visible", exists(cfg["runtime_dir"]))
    for label, path in sorted(cfg["sockets"].items()):
        emit(f"lc_sock_{label}_visible", exists(path))
        if exists(path) == "yes":
            emit(f"lc_sock_{label}_connect", unix_connect(path))
    emit("lc_host_abstract_socket_connect", unix_connect(cfg["abstract_socket"], abstract=True))

    # Network: interfaces and a host loopback listener.
    emit("lc_net_ifaces", ",".join(sorted(n for _, n in socket.if_nameindex())))
    emit("lc_host_loopback_listener", tcp("127.0.0.1", cfg["host_port"]))
    emit("lc_external_tcp", tcp(cfg["external_ip"], 443))

    # RLIMIT pins (hard limits).
    for name, res in (("rtprio", resource.RLIMIT_RTPRIO), ("nice", resource.RLIMIT_NICE),
                      ("memlock", resource.RLIMIT_MEMLOCK)):
        emit(f"lc_rl_{name}_hard", resource.getrlimit(res)[1])


def hold(seconds):
    time.sleep(seconds)
    emit("hold_done", True)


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
        cpu(float(sys.argv[2]), int(sys.argv[3]) if len(sys.argv) > 3 else 2)
    elif mode == "syscalls":
        syscalls()
    elif mode == "trimcheck":
        trimcheck()
    elif mode == "rlimits":
        rlimits()
    elif mode == "launcher":
        with open(sys.argv[2]) as fh:
            cfg = json.load(fh)
        launcher(cfg)  # after close, so the config fd is not counted
    elif mode == "hold":
        hold(float(sys.argv[2]))
    else:
        sys.exit("unknown mode")


if __name__ == "__main__":
    main()
