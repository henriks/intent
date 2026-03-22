---
id: SCN-retry-after-timeout
type: scenario
title: Retry after provider timeout
status: active
feature: FEAT-checkout-retry
given:
  - checkout session exists
  - first payment attempt timed out without final status
when:
  - system retries authorization using the same idempotency key
then:
  - at most one successful charge exists
  - checkout completes if provider confirms success
  - user is not double charged
touches:
  - CON-payment-attempt
---

This scenario captures the main ambiguity-handling path.
