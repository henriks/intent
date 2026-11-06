# Message inbox

This small example specifies one durable inbox and its `inbox deliver` operation.
It illustrates the complete authoring model; its policies are illustrative choices.

A [message](concepts/message.md) carries a sender, an ID, and text. The sender is
established by a [trusted caller](assumptions/trusted-caller.md), outside the inbox.
The inbox keeps an ordered delivery history and separate [receipts](concepts/receipt.md)
for recent messages. A receipt remembers identity, not credentials or message text.

Normally, [admission](capabilities/admission.md) sees a new identity and
[delivery](capabilities/delivery.md) appends its text to the history. The two state
changes happen [together](requirements/atomic-delivery.md). A retry with a retained
receipt reports `duplicate` and adds nothing. The [replay rule](requirements/replay.md)
uses a deliberately [bounded history](decisions/receipt-limit.md): after eviction,
the same message can be delivered again. This is not indefinite replay protection.

```mermaid
sequenceDiagram
    actor Caller
    participant Inbox
    Caller->>Inbox: Deliver message
    alt Receipt retained
        Inbox-->>Caller: duplicate
    else Identity absent
        Note over Inbox: Append delivery and retain receipt together
        Inbox-->>Caller: delivered
    end
```

The [operation contract](requirements/interface.md) defines input, output, and
failure behavior. Multiple calls share the same durable inbox; deployment selects
that instance. Internal storage and concurrency mechanisms remain open. There is
no history deletion, sender administration, or retrieval operation in this scope.
