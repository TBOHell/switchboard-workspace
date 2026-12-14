# Network Gateway specification

**Status:** Local Core/Gateway separation adopted; enforcement gated by G1-G3.

## Purpose
Provide a controlled boundary for explicitly approved network-enabled Switchboard components without becoming a dependency of local operation.

## Local Core independence
Local projects, local Git inspection/commits, Library, Workshop with installed apps, Knowledge Engine, local tools and local agents work without Gateway. Network-dependent tasks report unavailable and can be retried.

## Policy model
Each grant identifies component/agent/tool, destination/service, protocol/port where supported, purpose, direction, data classes, allowed operation (e.g. fetch vs push), duration/expiry, approval source, enforcement mechanism and audit requirements. Broad internet permission is not default.

## Credential mediation
Credentials remain in trusted host/Gateway-side broker. Agents do not receive reusable secrets. Operations are scoped and recorded; secret values never appear in prompts, logs, handoffs or sandbox paths.

## Git and research
Repository Manager requests a specific network operation through authorized mechanism. Fetch-on-entry is allowed only under project/network policy and is not integration. Researcher uses approved destinations and treats transmitted search terms/context as data leaving the Local Core.

## Enforcement
G1/G2/G3 test DNS, raw sockets, alternate routes, proxies, subprocesses, IPv4/IPv6, LAN reachability and failures as applicable. Do not claim Gateway-only networking unless bypass tests prove it.

## Uncontrolled components
Native applications that cannot be constrained are labelled not controlled/partly controlled/declared-only. UI/docs must not imply stronger guarantees.

## Acceptance
Allowed destinations work only through authorized routes where claimed; denied destinations fail and are logged; bypass drills fail; Gateway shutdown leaves local work running; credentials remain unavailable to agents.
