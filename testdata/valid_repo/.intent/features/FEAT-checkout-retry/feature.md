---
id: FEAT-checkout-retry
type: feature
title: Retry payment authorization safely
status: active
outcome: Allow checkout to recover from timeout ambiguity without risking duplicate charge.
in_scope:
  - retry after provider timeout
  - preserve idempotency across retries
out_of_scope:
  - changes to provider selection
  - UI redesign of checkout errors
touches:
  - CON-payment-attempt
  - CON-checkout-session
---

This feature introduces retry behavior when payment authorization outcome is unknown due to timeout.
