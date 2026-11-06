---
id: DEC-receipt-limit
type: decision
title: Retain the latest 512 receipts
addresses: [REQ-replay]
---

## Choice and rationale

Keep at most 512 [receipts](../concepts/receipt.md), accepting bounded memory for
replay protection. On a successful new delivery, evict the oldest receipt if
necessary, then retain the new identity as newest. Duplicates do not refresh order.

## Concrete limits

After 512 distinct successful deliveries, the first identity is still protected.
A 513th distinct delivery evicts it; repeating the first identity can then deliver
again. The [replay Requirement](../requirements/replay.md) and this Decision are
read together. No separate waiver or satisfaction category is needed.
