# Encrypted recovery rehearsal

2026-12-18. Galileo SteamOS KDE Linux amd64, Go 1.27.5, branch impl/cycle-0-integrated-foundations at 3e99fa07e12b7d49b2b40226a08852004aa3b1ad plus uncommitted work. No live media, private user material, production keys, publication or merge.

## Changes

- ADR-0048, backup-policy.md, backup-recovery.md, decision-register.md and phase-b-progress.md record the external SSD and separate key decision. No specific drive, hardware purchase, volume formatting or production cryptographic implementation selected.
- internal/backup/backup.go and backup_test.go add checked encryption and decryption callbacks, refusal of missing transforms and a finalization failure test. Compressed archive bytes go directly to the encryption writer. The existing bounded in-memory capture and temporary source database snapshot remain. No claim of streaming an arbitrarily large knowledge base.
- internal/core/recovery_trial_linux_amd64_test.go tests encrypted archive recovery. Disposable identity and independent inventory arrive through stdin in the reader process. The test covers wrong key, altered final byte, truncation, appended data, occupied destination and successful recovery of the SQLite catalog, journal, project manifest, two documents and a decision. No key is supplied through command arguments, logs or the environment.
- scripts/verify-library-drivers.sh pins a trial age dependency in disposable module copies. scripts/run-latitude-trials.sh clears the fixture variables. Build using the script. The trial module now requires Go 1.26 or newer. The desktop preview and production module dependency list were left alone.

## Verification and limitations

The offline race suite including vet and smoke checks passed. The first encrypted fixture passed functional tests but a binary scan flagged three advisories against x/crypto v0.55.0. Superseded local artifacts were set aside in build/superseded-do-not-use-K9d0QmOf. Do not distribute them. The replacement trial pins x/crypto v0.62.0 and age v1.4.0.

This trial simulates separate media in temporary directories on one computer. The fixture writer generates its own disposable key for testing. Real custody must separate the secret from the routine writer and backup medium. The trusted inventory still needs independently recoverable, authenticated storage. No encryption at rest for a physical SSD has been provisioned. There is no protection for live data yet.

## Next

Use the Latitude and an owner-identified external SSD for the independent recovery drill. Confirm an explicit device binding before writing. Use a new isolated restore target. Never require live Switchboard or its database to locate keys or validate the inventory. Before private deployment verify retrieval of the separately held recovery material with the original machine unavailable. Check missing and swapped media, interrupted writes, free space and actual coverage. No automatic cleanup.

## Replacement kit

Both updated driver race trials and both Core binary govulncheck scans passed. The packaged offline smoke drill passed six encrypted recovery runs outside Git. Extract build/latitude-trials-sealed.tar.gz outside Git on local storage and run bash run.sh "$PWD" from the extracted directory on the Latitude. SHA-256 c7d9c20fad7196cbe4f6f6c224c8c7ec338b56e50d0459fe27adcf4ab79213d0.
