# Third-party notices

Switchboard is licensed under AGPL-3.0-or-later (see [LICENSE](LICENSE)). The material below comes from other projects and keeps its own license.

| Component | Use | License |
|---|---|---|
| [santhosh-tekuri/jsonschema](https://github.com/santhosh-tekuri/jsonschema) v5.3.1 | Go dependency, compiled into binaries | [Apache-2.0](LICENSES/Apache-2.0.txt) |
| Default seccomp profile from [containers/common](https://github.com/containers/common) (Podman) | Starting point for the allow list in `policy/seccomp/agent-x86_64.json` and the files compiled from it; reviewed and changed call by call | [Apache-2.0](LICENSES/Apache-2.0.txt) |

Local preview builds can also bundle `modernc.org/sqlite` and its dependencies, and `tkinterdnd2`. These are not part of this repository. Include their notices before distributing a build that contains them.
