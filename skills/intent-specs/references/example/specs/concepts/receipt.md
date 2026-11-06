---
id: CON-receipt
type: concept
title: Receipt
---

A receipt is the inbox's durable memory that a [message identity](message.md)
was delivered. Receipts contain identity and insertion order, separately from
the delivery history's message text. Initially both histories are empty.

Evicting a receipt does not remove a past delivery. It ends the selected replay
protection for that identity; it neither revokes sender authority nor deletes text.
