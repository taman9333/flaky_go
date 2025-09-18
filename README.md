```mermaid
flowchart TD
    A[GitHub Issue Created] --> B[GitHub sends webhook via ngrok]
    B --> C[App receives POST request]
    C --> D{Is request method POST?}
    
    D -->|No| E[Return 405 Method Not Allowed]
    D -->|Yes| F[Read request body]
    
    F --> G{Valid webhook signature?}
    G -->|No| H[Return 401 Unauthorized]
    G -->|Yes| I[Get event type from header]
    
    I --> J{Is event type 'issues'?}
    J -->|No| K[Log: Ignoring event<br/>Return 200 OK]
    J -->|Yes| L[Parse JSON payload]
    
    L --> M{Is action 'opened'?}
    M -->|No| N[Log: Ignoring action<br/>Return 200 OK]
    M -->|Yes| O[Extract issue details]
    
    O --> P{Does issue body contain<br/>'Estimate: X days'?}
    P -->|Yes| Q[Log: Estimate found<br/>Return 200 OK]
    P -->|No| R[Generate JWT token]
    
    R --> S[Create installation client]
    S --> T[Post reminder comment]
    T --> U[Log: Comment posted<br/>Return 200 OK]
    
    style A fill:#e1f5fe
    style B fill:#f3e5f5
    style P fill:#fff3e0
    style T fill:#e8f5e8
    style H fill:#ffebee
    style E fill:#ffebee
```