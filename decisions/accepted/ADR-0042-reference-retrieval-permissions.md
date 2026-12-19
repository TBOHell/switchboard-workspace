# ADR-0042 — Combined read consent for reference retrieval

Accepted by the owner on 2026-12-18.

Offer one understandable consent covering file.read, asset.read and knowledge.read together for the exact session, project and source declaration including its authority version. Apply ADR-0025 separately to all three operations. All must be current. Check before access and again for each inspection. Exclude denied sources before reporting matches, metadata, counts or excerpts.

Registration, an old citation and membership in another project confer no read permission. No write, native launch, delegation or network rights follow. Revocation of any required grant blocks subsequent retrieval. This decision does not select consent persistence, expiry defaults, wire format, toolkit or database driver.
