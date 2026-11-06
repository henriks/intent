---
id: CAP-admission
type: capability
title: Admission
---

## Purpose and ordinary flow

Decide whether an incoming [message](../concepts/message.md) should be delivered.
Look for its identity in the inbox's [receipts](../concepts/receipt.md). An absent
identity proceeds to [delivery](delivery.md); a retained identity is a duplicate.
The [replay rule](../requirements/replay.md) and [receipt bound](../decisions/receipt-limit.md)
define the protection window. The [operation contract](../requirements/interface.md)
defines how the caller submits a message.

## State and actions

Keep unique receipts in insertion order, initially empty. A successful new
delivery retains a receipt, applying the selected bound. A duplicate returns
`duplicate`, without changing receipt order, text, or delivery history.
Admission and delivery obey the [atomicity rule](../requirements/atomic-delivery.md).
