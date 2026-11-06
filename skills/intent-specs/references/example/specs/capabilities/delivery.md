---
id: CAP-delivery
type: capability
title: Delivery
---

## Purpose and ordinary flow

Preserve each admitted [message](../concepts/message.md) in the inbox's delivery
history. [Admission](admission.md) determines whether it is new within the selected
replay window. A successful call appends the sender, ID, and text unchanged and
returns `delivered`, under the [operation contract](../requirements/interface.md).

## State and actions

Keep an ordered durable sequence of delivered messages, initially empty. Appending
one leaves prior deliveries unchanged. The [atomicity rule](../requirements/atomic-delivery.md)
coordinates the append with its receipt and competing calls. No deletion occurs
in this scope. A receipt eviction may permit another delivery of the same identity,
as explained by the [replay rule](../requirements/replay.md).
