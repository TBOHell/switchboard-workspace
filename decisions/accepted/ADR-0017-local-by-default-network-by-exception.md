# ADR-0017: Local by Default, Network by Exception

**Status:** Accepted

## Decision
Network access is disabled by default. A component receives network capability only through an explicit, reviewable grant that names the component, destination, purpose, direction/operation and data class. Installing a tool or selecting an agent does not grant network access.

## Consequences
- Project files, Library, Knowledge Engine and local agents operate locally by default.
- Gateway mediates approved network-enabled operations where technically enforceable.
- Credentials are brokered and not exposed to agents.
- Uncontrolled native applications are labelled accurately; no false claim of Gateway-only networking.
- Network grants are independently revocable and audited.
