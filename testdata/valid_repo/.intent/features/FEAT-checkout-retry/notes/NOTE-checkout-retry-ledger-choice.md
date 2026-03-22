---
id: NOTE-checkout-retry-ledger-choice
type: note
title: Use append-only payment events for retry tracking
status: active
feature: FEAT-checkout-retry
decision: Record retry-relevant payment state changes as append-only events.
because:
  - preserves reconstructable history
  - supports ambiguity resolution after timeout
rejected:
  - overwrite-in-place payment status
consequences:
  - retry resolution logic reads event history
---

This note explains why append-only storage was chosen for this feature.
