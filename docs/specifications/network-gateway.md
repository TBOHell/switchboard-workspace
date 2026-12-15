# Network Gateway specification

**Status:** Local Core/Gateway separation adopted; enforcement gated by G1-G3.

## Purpose
Provide a controlled boundary for explicitly approved network-enabled Switchboard components without becoming a dependency of local operation.

## Local Core independence
Local projects, local Git inspection/commits, Library, Workshop with installed apps, Knowledge Engine, local tools and local agents work without Gateway. Network-dependent tasks report unavailable and can be retried. No silent direct-network fallback is permitted when Gateway is unavailable.

## Policy model
Each grant identifies component/agent/tool, destination/service, protocol/port where supported, purpose, direction, data classes, allowed operation (e.g. fetch vs push), duration/expiry, approval source, enforcement mechanism and audit requirements. Broad internet permission is not default.

## Request flow
A trusted Local Core component requests one specific operation through Gateway. Gateway derives component/session identity from the trusted local channel, evaluates destination, purpose, operation, data class, approval and expiry, then performs or brokers the operation. See the Gateway request contract.

Redirects are re-evaluated. A permitted domain cannot redirect to an unapproved domain or private/LAN destination. Responses are untrusted and bounded; they enter source intake or staging rather than being executed.

## Credential mediation
Credentials remain in trusted host/Gateway-side broker. Agents do not receive reusable secrets. Prefer protocol-level operation brokering (such as a Git fetch) over generic credential-bearing proxy access. Operations are scoped and recorded; secret values never appear in prompts, logs, handoffs or sandbox paths.

## Git and research
Repository Manager requests a specific network operation through authorized mechanism. Fetch-on-entry is allowed only under project/network policy and is not integration. Researcher uses approved destinations and treats transmitted search terms/context as data leaving the Local Core.

## Browsing routes
Documentation only (ADR-0029, owner 2026-12-15); not designed in detail or built. An agent-operated browser cannot use operation brokering, so it gets a distinct browsing route type rather than a generic proxy. A browsing route states allowed destinations, redirect handling (each hop checked against the same policy), refusal of private, loopback, link-local and LAN addresses after DNS resolution (rebinding included), the data classes that may leave in requests and form input, download handling (into the instance outbox, then Staging and Review), and logging. No credentials are injected. Open-web browsing waits for G2/G3 and these drills; until then agent-operated browsers run with no network on local pages only.

## Agent Director publication and external submissions
Projection generation and local export work offline. Publishing a projection to a remote repository/service is a distinct outbound operation through Gateway, requiring destination/audience/data-class policy and approval bound to the exact projection digest. External submissions return through an approved Gateway/Repository Manager route or explicit user import; they are untrusted and enter Staging and Review.

## Enforcement
G1/G2/G3 test DNS, raw sockets, alternate routes, proxies, subprocesses, IPv4/IPv6, LAN reachability, redirects, DNS rebinding and failures as applicable. Do not claim Gateway-only networking unless bypass tests prove it.

## Uncontrolled components
Native applications that cannot be constrained are labelled not controlled/partly controlled/declared-only. UI/docs must not imply stronger guarantees.

## Acceptance
Allowed destinations work only through authorized routes where claimed; denied destinations fail and are logged; redirects cannot bypass policy; bypass drills fail; Gateway shutdown leaves local work running; credentials remain unavailable to agents; Agent Director publication and external submission never bypass Gateway.
