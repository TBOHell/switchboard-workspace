# ADR-0044 — One-time managed import permission

Accepted by the owner on 2026-12-18.

Explicit selection permits Core to read the selected file for preview. Confirmation authorizes one verified copy and registration in the displayed project. Bind that operation to the exact source version, digest, destination, reserved identity and duplicate choice. A changed preview requires fresh confirmation. Replaying the same operation may return its verified receipt without performing another write.

No source mutation, overwrite, unrelated file access, retained read permission, agent access or indexing privilege follows. ADR-0042 governs subsequent retrieval. The decision grants no automatic cleanup or production deployment exemption.
