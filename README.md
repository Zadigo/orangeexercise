# Orange Exercise

A simple project that illustrates how a local router receives messages from a producer via RabbitMQ.

## Architecture

```mermaid
flowchart LR

G(GCP) --> R(RabbitMQ)
AZ(Azure) --> R
R --> A(SimpleAlerter)
```
