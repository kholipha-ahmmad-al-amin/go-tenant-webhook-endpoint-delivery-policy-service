# Go Tenant Webhook Endpoint Registry and Delivery Policy Service

## The Problem

Multi tenant webhook integrations need endpoint ownership and event subscription rules, yet unfiltered deliveries and retry duplicates can create noise, billing errors, and downstream inconsistency.

## The Solution

This Go service registers tenant webhook endpoints, validates URLs, filters event types, deduplicates delivery identifiers, and tracks pending delivery state for each endpoint.

## Live Demo & Tech Stack

| Layer | Technologies |
|---|---|
| Runtime | Go 1.22 |
| API | Standard library net/http and JSON |
| Policy | Tenant endpoint registry and event subscriptions |
| Reliability | Event delivery deduplication and state tracking |
| Quality | Go tests and GitHub Actions |

## Local Setup & Run Instructions

```bash
go test ./...
./start-lan.sh
```

The service binds to `0.0.0.0:8810`. Production deployment should add HMAC signing, endpoint ownership controls, durable delivery queues, retry policies, and TLS.

## System Documentation (Mermaid.js)

### System Architecture Diagram
```mermaid
flowchart LR
 Tenant[Tenant application] --> API[Webhook policy API]
 API --> Endpoints[(Endpoint registry)]
 API --> Filter[Event subscription filter]
 Filter --> Queue[(Delivery queue)]
 Queue --> Endpoint[Webhook endpoint]
 Queue --> State[(Delivery state)]
```

### Entity-Relationship Diagram (ERD)
```mermaid
erDiagram
 TENANT ||--o{ ENDPOINT : owns
 ENDPOINT ||--o{ DELIVERY : receives
 TENANT { string id string name }
 ENDPOINT { string id string tenant_id string url }
 DELIVERY { string event_id string endpoint_id string event_type string status }
```

### Data Flow Diagram
```mermaid
flowchart TB
 Event[Event request] --> Tenant[Identify tenant endpoint]
 Tenant --> Filter[Filter subscribed event type]
 Filter --> Dedup[Check event id]
 Dedup --> Queue[Queue delivery]
 Queue --> Endpoint[Send to endpoint]
 Endpoint --> State[Record delivery state]
```

### Use Case Diagram
```mermaid
flowchart LR
 Tenant((Tenant owner)) --> Register[Register endpoint]
 Tenant --> Subscribe[Select event types]
 Worker((Delivery worker)) --> Deliver[Deliver event]
 Operator((Operations engineer)) --> Summary[Review delivery summary]
 Register --> Console[Webhook policy service]
 Subscribe --> Console
 Deliver --> Console
 Summary --> Console
```

### Sequence Diagram for the Core User Interaction Loop
```mermaid
sequenceDiagram
 participant T as Tenant application
 participant A as Webhook API
 participant F as Event filter
 participant Q as Delivery queue
 participant E as Endpoint
 T->>A: Submit event delivery request
 A->>F: Check endpoint subscription
 F->>Q: Enqueue new event id
 Q->>E: Deliver event
 E-->>Q: Return delivery result
 Q-->>A: Record delivery state
```

## Owner

Created and maintained by Kholipha Ahmmad Al-Amin.

Software Engineer and AI Specialist.

Founder and CEO of EquiSaaS BD.

Principal Consultant at AR IT Consultancy.

Full Stack Developer and SaaS Product Builder.

### Official links

- Portfolio: https://kholipha-ahmmad-al-amin.equisaas-bd.com/
- GitHub: https://github.com/kholipha-ahmmad-al-amin
- LinkedIn: https://www.linkedin.com/in/kholipha-ahmmad-al-amin
- X: https://x.com/al_amin5519
- Facebook: https://www.facebook.com/kholipha.ahmmad.al.amin
- Instagram: https://www.instagram.com/kholipha-ahmmad-al-amin

## Ownership

This project was created and is maintained by Kholipha Ahmmad Al-Amin.
