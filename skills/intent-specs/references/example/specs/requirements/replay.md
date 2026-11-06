---
id: REQ-replay
type: requirement
title: Suppress replay within the selected history
specifies: [CAP-admission, CAP-delivery]
assumes: [ASM-caller]
---

The purpose is to avoid repeated delivery of the same [message](../concepts/message.md).
The required guarantee applies while its [receipt](../concepts/receipt.md) is retained:
a repeated identity must return `duplicate` without adding a delivery, including
across restarts. The [512-receipt Decision](../decisions/receipt-limit.md) selects
the accepted limit of this guarantee. There is no indefinite replay-memory obligation.

After eviction, repeating that identity is allowed to return `delivered` and append
the submitted text again. Distinct senders with the same ID remain independent.
