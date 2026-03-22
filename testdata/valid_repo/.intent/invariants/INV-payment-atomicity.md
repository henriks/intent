---
id: INV-payment-atomicity
type: invariant
title: Payment is atomic
status: active
statement: A checkout session results in at most one successful external charge.
applies_to:
  - FEAT-checkout-retry
verified_by:
  - SCN-retry-after-timeout
---

This invariant protects against duplicate charge behavior.
