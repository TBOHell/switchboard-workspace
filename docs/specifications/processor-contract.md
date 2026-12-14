# Knowledge Engine processor contract

**Status:** Proposed contract for M3; processor execution is isolated and bounded.

## 1. Processor role
A processor converts a specific source format/version into typed derived records. It does not decide truth, approve knowledge, modify originals or gain broad project access. Processor output is untrusted derived data until validated and catalogued.

## 2. Registration
Each processor declares stable processor ID/version, publisher/source and installation provenance, supported media types and format versions, input limits, output record types/schema versions, resource profile/timeout, filesystem/network requirements, dependencies/runtime, determinism characteristics, error behavior and conformance fixtures.

## 3. Input envelope
The Engine supplies a read-only source reference, immutable source version/fingerprint, exact locator, permitted byte range where possible, processor options, resource budget and cancellation channel. Processor does not receive unrestricted project paths or credentials.

For formats requiring filesystem access, materialize only the source into a temporary read-only sandbox path. Avoid following symlinks outside the approved root.

## 4. Output envelope
Each output contains source ID/version, processor ID/version, output schema version, record type, exact locator, content/payload reference, extraction timestamp, warnings, completeness state and digest. A processor must identify unsupported/partial extraction. It cannot set knowledge state to Verified or Decided.

## 5. Resource and safety limits
Enforce maximum bytes, decompressed size, archive entries/depth, pages/objects, CPU, memory, process count and wall time. Deny network. Treat PDFs, images, CAD files, archives and embedded metadata as hostile. Reject path traversal and decompression bombs. Kill processor on budget exhaustion and retain a safe diagnostic record.

## 6. Failure behavior
Distinguish unsupported format, malformed input, encrypted/password-protected, resource limit, timeout, crash, partial extraction and storage failure. Do not silently treat empty output as successful extraction. Preserve source and previous successful derived records; mark new attempt failed/partial.

## 7. Versioning and reprocessing
A processor version/configuration change creates a new extraction run. Derived outputs reference exact processor version and source version. Reprocessing does not overwrite prior provenance; it creates a superseding result. Deterministic output is expected only when declared and tested.

## 8. Initial stations
Markdown/plain text; PDF text with page/character locators; image metadata; tested Krita metadata; CAD metadata-only. Each station has explicit fixture coverage and limitations. OCR, geometry interpretation and semantic image understanding are separate optional processors, not assumed baseline behavior.

## 9. Acceptance
Malicious/malformed/oversized inputs are contained; output has exact source/version/locator; processor cannot write originals or access network; failures preserve prior data; reprocessing creates traceable new runs; unsupported formats are disclosed.
